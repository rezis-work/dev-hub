package httpserver

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/messaging"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/go-chi/chi/v5"
)

type createConnectionPayload struct {
	RecipientUsername string `json:"recipient_username"`
	ProjectSlug       string `json:"project_slug"`
	RoleTitle         string `json:"role_title"`
	Pitch             string `json:"pitch"`
}

type respondConnectionPayload struct {
	Action string `json:"action"` // accept | decline
}

type startConversationPayload struct {
	PeerUsername string `json:"peer_username"`
	ProjectSlug  string `json:"project_slug"`
}

type sendMessagePayload struct {
	Body string `json:"body"`
}

func (s *Server) handleListConnections(w http.ResponseWriter, r *http.Request) {
	if s.discoveryStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())

	incoming, outgoing, err := s.discoveryStore.ListConnectionRequests(r.Context(), user.ID)
	if err != nil {
		s.logger.Error("list_connections_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load connection requests")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"incoming": incoming,
		"outgoing": outgoing,
	})
}

func (s *Server) handleCreateConnection(w http.ResponseWriter, r *http.Request) {
	if s.discoveryStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())

	var req createConnectionPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	recipient := strings.TrimSpace(req.RecipientUsername)
	pitch := strings.TrimSpace(req.Pitch)
	roleTitle := strings.TrimSpace(req.RoleTitle)

	if recipient == "" {
		writeError(w, http.StatusBadRequest, "recipient_username is required")
		return
	}
	if len(pitch) < 10 || len(pitch) > 2000 {
		writeError(w, http.StatusBadRequest, "pitch must be between 10 and 2000 characters")
		return
	}
	if len(roleTitle) > 80 {
		writeError(w, http.StatusBadRequest, "role_title must be at most 80 characters")
		return
	}

	created, err := s.discoveryStore.CreateConnectionRequest(r.Context(), repository.CreateConnectionInput{
		SenderID:          user.ID,
		RecipientUsername: recipient,
		ProjectSlug:       strings.TrimSpace(req.ProjectSlug),
		RoleTitle:         roleTitle,
		Pitch:             pitch,
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "recipient engineer not found")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.broker.Publish([]string{created.Recipient.UserID}, messaging.Event{
		Type:    "connection_request",
		Payload: created,
	})

	writeJSON(w, http.StatusCreated, map[string]any{"connection": created})
}

func (s *Server) handleRespondConnection(w http.ResponseWriter, r *http.Request) {
	if s.discoveryStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	reqID := chi.URLParam(r, "id")

	var req respondConnectionPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action != "accept" && action != "decline" {
		writeError(w, http.StatusBadRequest, "action must be 'accept' or 'decline'")
		return
	}

	updated, conv, err := s.discoveryStore.RespondConnectionRequest(r.Context(), reqID, user.ID, action == "accept")
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "pending connection request not found")
			return
		}
		s.logger.Error("respond_connection_failed", "request_id", reqID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update connection request")
		return
	}

	s.broker.Publish([]string{updated.Sender.UserID, updated.Recipient.UserID}, messaging.Event{
		Type: "connection_updated",
		Payload: map[string]any{
			"connection":   updated,
			"conversation": conv,
		},
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"connection":   updated,
		"conversation": conv,
	})
}

func (s *Server) handleListConversations(w http.ResponseWriter, r *http.Request) {
	if s.discoveryStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	convs, err := s.discoveryStore.ListConversations(r.Context(), user.ID)
	if err != nil {
		s.logger.Error("list_conversations_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load conversations")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversations": convs})
}

func (s *Server) handleStartConversation(w http.ResponseWriter, r *http.Request) {
	if s.discoveryStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())

	var req startConversationPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if strings.TrimSpace(req.PeerUsername) == "" {
		writeError(w, http.StatusBadRequest, "peer_username is required")
		return
	}

	conv, err := s.discoveryStore.GetOrCreateConversationByUsername(
		r.Context(),
		user.ID,
		req.PeerUsername,
		strings.TrimSpace(req.ProjectSlug),
	)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "engineer not found")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversation": conv})
}

func (s *Server) handleListMessages(w http.ResponseWriter, r *http.Request) {
	if s.discoveryStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	convID := chi.URLParam(r, "id")

	msgs, err := s.discoveryStore.ListMessages(r.Context(), convID, user.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "conversation not found")
			return
		}
		s.logger.Error("list_messages_failed", "conversation_id", convID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load messages")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}

func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	if s.discoveryStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	convID := chi.URLParam(r, "id")

	var req sendMessagePayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	body := strings.TrimSpace(req.Body)
	if len(body) < 1 || len(body) > 4000 {
		writeError(w, http.StatusBadRequest, "message must be between 1 and 4000 characters")
		return
	}

	msg, peerID, err := s.discoveryStore.SendMessage(r.Context(), convID, user.ID, body)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "conversation not found")
			return
		}
		s.logger.Error("send_message_failed", "conversation_id", convID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to send message")
		return
	}

	s.broker.Publish([]string{user.ID, peerID}, messaging.Event{
		Type:    "message",
		Payload: msg,
	})

	writeJSON(w, http.StatusCreated, map[string]any{"message": msg})
}

// handleMessagesStream streams real-time SSE events (new messages, intro requests) for the signed-in user.
func (s *Server) handleMessagesStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	user := userFromContext(r.Context())
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	events, unsubscribe := s.broker.Subscribe(user.ID)
	defer unsubscribe()

	// Send initial handshake event so EventSource transitions cleanly to open.
	_, _ = fmt.Fprintf(w, "event: ready\ndata: {\"user_id\":%q}\n\n", user.ID)
	flusher.Flush()

	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case raw := <-events:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
			flusher.Flush()
		case <-heartbeat.C:
			_, _ = fmt.Fprint(w, ": heartbeat\n\n")
			flusher.Flush()
		}
	}
}
