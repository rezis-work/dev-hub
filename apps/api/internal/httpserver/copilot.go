package httpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/devhub/software-engineer-hub/apps/api/internal/ai"
	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/go-chi/chi/v5"
)

type createThreadRequest struct {
	Title string `json:"title"`
}

type sendCopilotMessageRequest struct {
	Message string `json:"message"`
}

type copilotDonePayload struct {
	Content          string                    `json:"content"`
	Model            string                    `json:"model"`
	Provider         string                    `json:"provider"`
	PromptTokens     int                       `json:"prompt_tokens"`
	CompletionTokens int                       `json:"completion_tokens"`
	TotalTokens      int                       `json:"total_tokens"`
	Cards            []domain.CopilotCard      `json:"cards"`
	ToolEvents       []domain.CopilotToolEvent `json:"tool_events"`
}

func (s *Server) freeTokenLimit() int64 {
	if s.cfg.AIFreePlanTokenLimit > 0 {
		return s.cfg.AIFreePlanTokenLimit
	}
	return 50000
}

// checkQuotaRemaining ensures the user still has AI tokens left under their plan (50k free plan).
func (s *Server) checkQuotaRemaining(ctx context.Context, userID string) (*domain.AIQuota, bool) {
	if s.copilotStore == nil {
		return nil, true
	}
	q, err := s.copilotStore.GetOrCreateQuota(ctx, userID, s.freeTokenLimit())
	if err != nil {
		s.logger.Warn("quota_check_failed", "user_id", userID, "error", err)
		return nil, true
	}
	return q, q.TokensRemaining > 0
}

func (s *Server) handleGetAIQuota(w http.ResponseWriter, r *http.Request) {
	if s.copilotStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	q, err := s.copilotStore.GetOrCreateQuota(r.Context(), user.ID, s.freeTokenLimit())
	if err != nil {
		s.logger.Error("get_ai_quota_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load AI quota")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"quota": q})
}

func (s *Server) handleListCopilotThreads(w http.ResponseWriter, r *http.Request) {
	if s.copilotStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	threads, err := s.copilotStore.ListThreads(r.Context(), user.ID)
	if err != nil {
		s.logger.Error("list_copilot_threads_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load Copilot threads")
		return
	}
	quota, _ := s.copilotStore.GetOrCreateQuota(r.Context(), user.ID, s.freeTokenLimit())
	writeJSON(w, http.StatusOK, map[string]any{
		"threads": threads,
		"quota":   quota,
	})
}

func (s *Server) handleCreateCopilotThread(w http.ResponseWriter, r *http.Request) {
	if s.copilotStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	var req createThreadRequest
	_ = decodeJSON(r, &req)

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "New Copilot Chat"
	}
	if len(title) > 100 {
		title = title[:100]
	}

	thread, err := s.copilotStore.CreateThread(r.Context(), user.ID, title)
	if err != nil {
		s.logger.Error("create_copilot_thread_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create Copilot thread")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"thread": thread})
}

func (s *Server) handleGetCopilotThread(w http.ResponseWriter, r *http.Request) {
	if s.copilotStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	threadID := chi.URLParam(r, "id")

	thread, err := s.copilotStore.GetThread(r.Context(), threadID, user.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "thread not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load thread")
		return
	}

	messages, err := s.copilotStore.ListThreadMessages(r.Context(), threadID, user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load thread messages")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"thread":   thread,
		"messages": messages,
	})
}

func (s *Server) handleDeleteCopilotThread(w http.ResponseWriter, r *http.Request) {
	if s.copilotStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	threadID := chi.URLParam(r, "id")

	if err := s.copilotStore.DeleteThread(r.Context(), threadID, user.ID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "thread not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete thread")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSendCopilotMessage(w http.ResponseWriter, r *http.Request) {
	if s.copilotStore == nil || s.aiClient == nil {
		writeError(w, http.StatusServiceUnavailable, "Copilot service unavailable")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	user := userFromContext(r.Context())
	threadID := chi.URLParam(r, "id")

	// 1. Check 50k Free-Plan AI Token Quota before calling AI
	quota, allowed := s.checkQuotaRemaining(r.Context(), user.ID)
	if !allowed {
		writeJSON(w, http.StatusPaymentRequired, map[string]any{
			"error": fmt.Sprintf("You have used all %d free-plan AI tokens. Upgrade to continue using Helper AI.", quota.TokenLimit),
			"quota": quota,
		})
		return
	}

	var req sendCopilotMessageRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	prompt := strings.TrimSpace(req.Message)
	if len(prompt) < 1 || len(prompt) > 4000 {
		writeError(w, http.StatusBadRequest, "message must be between 1 and 4000 characters")
		return
	}

	// 2. Verify thread ownership and load prior history
	thread, err := s.copilotStore.GetThread(r.Context(), threadID, user.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Copilot thread not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to verify thread")
		return
	}

	priorMsgs, err := s.copilotStore.ListThreadMessages(r.Context(), threadID, user.ID)
	if err != nil {
		priorMsgs = nil
	}

	// Persist user message immediately and auto-title new thread from first prompt
	if _, err := s.copilotStore.AppendMessage(r.Context(), repository.AppendCopilotMessageInput{
		ThreadID: threadID,
		Role:     "user",
		Content:  prompt,
	}); err != nil {
		s.logger.Error("append_user_copilot_msg_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to save message")
		return
	}

	if len(priorMsgs) == 0 && (thread.Title == "" || thread.Title == "New Copilot Chat") {
		title := prompt
		if len(title) > 56 {
			title = title[:53] + "..."
		}
		_ = s.copilotStore.UpdateThreadTitle(r.Context(), threadID, user.ID, title)
	}

	history := make([]ai.CopilotHistoryItem, 0, len(priorMsgs))
	for _, m := range priorMsgs {
		history = append(history, ai.CopilotHistoryItem{Role: m.Role, Content: m.Content})
	}

	// 3. Open SSE stream to Python LangGraph Copilot
	upstream, err := s.aiClient.StreamCopilot(r.Context(), ai.CopilotStreamRequest{
		ThreadID: threadID,
		UserID:   user.ID,
		Username: user.Username,
		Message:  prompt,
		History:  history,
	})
	if err != nil {
		s.logger.Error("copilot_upstream_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusBadGateway, "Helper AI service is temporarily unreachable")
		return
	}
	defer upstream.Body.Close()

	// 4. Stream SSE frames through to browser while capturing the final `done` payload
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	scanner := bufio.NewScanner(upstream.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var currentEvent string
	var donePayload *copilotDonePayload

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "event:") {
			currentEvent = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") && currentEvent == "done" {
			rawJSON := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			var parsed copilotDonePayload
			if err := json.Unmarshal([]byte(rawJSON), &parsed); err == nil {
				donePayload = &parsed
			}
		} else if line == "" {
			currentEvent = ""
		}

		_, _ = fmt.Fprintln(w, line)
		flusher.Flush()
	}

	// 5. Persist assistant reply + deduct exact tokens from the 50,000 free-plan quota
	if donePayload != nil {
		_, _ = s.copilotStore.AppendMessage(context.Background(), repository.AppendCopilotMessageInput{
			ThreadID:   threadID,
			Role:       "assistant",
			Content:    donePayload.Content,
			Cards:      donePayload.Cards,
			ToolEvents: donePayload.ToolEvents,
			TokensUsed: donePayload.TotalTokens,
			Model:      donePayload.Model,
		})

		tid := threadID
		updatedQuota, err := s.copilotStore.RecordTokenUsage(context.Background(), repository.RecordTokenUsageInput{
			UserID:           user.ID,
			Feature:          "copilot",
			Model:            donePayload.Model,
			PromptTokens:     donePayload.PromptTokens,
			CompletionTokens: donePayload.CompletionTokens,
			TotalTokens:      donePayload.TotalTokens,
			ThreadID:         &tid,
			DefaultLimit:     s.freeTokenLimit(),
		})
		if err == nil && updatedQuota != nil {
			qBytes, _ := json.Marshal(updatedQuota)
			_, _ = fmt.Fprintf(w, "event: quota\ndata: %s\n\n", qBytes)
			flusher.Flush()
		}
	}
}
