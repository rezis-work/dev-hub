package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
)

type Client struct {
	baseURL       string
	internalToken string
	httpClient    *http.Client
	aiHTTPClient  *http.Client
}

type HealthStatus struct {
	Status         string `json:"status"`
	Service        string `json:"service"`
	Version        string `json:"version"`
	Provider       string `json:"provider"`
	Model          string `json:"model"`
	LangGraphReady bool   `json:"langgraph_ready"`
}

type SmokeResponse struct {
	Response string `json:"response"`
	Provider string `json:"provider"`
}

type EnhanceBulletRequest struct {
	Bullet    string   `json:"bullet"`
	Role      string   `json:"role"`
	Company   string   `json:"company"`
	TechStack []string `json:"tech_stack"`
}

type BulletVariant struct {
	Style     string `json:"style"`
	Text      string `json:"text"`
	Rationale string `json:"rationale"`
}

type EnhanceBulletResponse struct {
	Critique string          `json:"critique"`
	Variants []BulletVariant `json:"variants"`
	Provider string          `json:"provider"`
}

type TailorCVRequest struct {
	CV             domain.CVContent `json:"cv"`
	JobDescription string           `json:"job_description"`
	TargetRole     string           `json:"target_role"`
}

type TailorBulletSuggestion struct {
	Company   string `json:"company"`
	Original  string `json:"original"`
	Suggested string `json:"suggested"`
	Reason    string `json:"reason"`
}

type TailorCVResponse struct {
	MatchScore        int                      `json:"match_score"`
	MatchedSkills     []string                 `json:"matched_skills"`
	MissingSkills     []string                 `json:"missing_skills"`
	TailoredSummary   string                   `json:"tailored_summary"`
	BulletSuggestions []TailorBulletSuggestion `json:"bullet_suggestions"`
	Advice            []string                 `json:"advice"`
	Provider          string                   `json:"provider"`
}

type BootstrapCVRequest struct {
	RawText string `json:"raw_text"`
}

type BootstrapCVResponse struct {
	CV       domain.CVContent `json:"cv"`
	Notes    string           `json:"notes"`
	Provider string           `json:"provider"`
}

type FetchJobRequest struct {
	URL string `json:"url"`
}

type FetchJobResponse struct {
	OK             bool   `json:"ok"`
	URL            string `json:"url"`
	Company        string `json:"company"`
	Role           string `json:"role"`
	Description    string `json:"description"`
	Source         string `json:"source"`
	FallbackNeeded bool   `json:"fallback_needed"`
	Reason         string `json:"reason"`
}

type AssistCVRequest struct {
	Instruction    string            `json:"instruction"`
	CurrentCV      *domain.CVContent `json:"current_cv,omitempty"`
	ProfileContext string            `json:"profile_context,omitempty"`
	Section        string            `json:"section,omitempty"`
}

type AssistCVResponse struct {
	CV             domain.CVContent `json:"cv"`
	SuggestedTitle string           `json:"suggested_title"`
	ChangesSummary []string         `json:"changes_summary"`
	Provider       string           `json:"provider"`
}

type GenerateTailoredCVRequest struct {
	MasterCV       domain.CVContent `json:"master_cv"`
	JobDescription string           `json:"job_description"`
	TargetCompany  string           `json:"target_company,omitempty"`
	TargetRole     string           `json:"target_role,omitempty"`
	Instructions   string           `json:"instructions,omitempty"`
}

type GenerateTailoredCVResponse struct {
	CV             domain.CVContent `json:"cv"`
	SuggestedTitle string           `json:"suggested_title"`
	TargetCompany  string           `json:"target_company"`
	TargetRole     string           `json:"target_role"`
	MatchScore     int              `json:"match_score"`
	MatchedSkills  []string         `json:"matched_skills"`
	MissingSkills  []string         `json:"missing_skills"`
	KeyChanges     []string         `json:"key_changes"`
	Advice         []string         `json:"advice"`
	CoverPitch     string           `json:"cover_pitch"`
	Provider       string           `json:"provider"`
}

type EmbedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Dimensions int         `json:"dimensions"`
	Provider   string      `json:"provider"`
}

type CopilotHistoryItem struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type CopilotStreamRequest struct {
	ThreadID string               `json:"thread_id"`
	UserID   string               `json:"user_id"`
	Username string               `json:"username"`
	Message  string               `json:"message"`
	History  []CopilotHistoryItem `json:"history"`
}

func NewClient(baseURL, internalToken string) *Client {
	return &Client{
		baseURL:       baseURL,
		internalToken: internalToken,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		aiHTTPClient: &http.Client{
			Timeout: 65 * time.Second,
		},
	}
}

func (c *Client) Health(ctx context.Context) (*HealthStatus, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/healthz", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ai service returned status %d", resp.StatusCode)
	}

	var status HealthStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, fmt.Errorf("decode ai health response: %w", err)
	}
	return &status, nil
}

func (c *Client) Smoke(ctx context.Context, prompt string) (*SmokeResponse, error) {
	var out SmokeResponse
	if err := c.postInternal(ctx, c.httpClient, "/internal/smoke", map[string]string{"prompt": prompt}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) EnhanceCVBullet(ctx context.Context, in EnhanceBulletRequest) (*EnhanceBulletResponse, error) {
	var out EnhanceBulletResponse
	if err := c.postInternal(ctx, c.aiHTTPClient, "/internal/cv/enhance-bullet", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) TailorCV(ctx context.Context, in TailorCVRequest) (*TailorCVResponse, error) {
	var out TailorCVResponse
	if err := c.postInternal(ctx, c.aiHTTPClient, "/internal/cv/tailor", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) BootstrapCV(ctx context.Context, in BootstrapCVRequest) (*BootstrapCVResponse, error) {
	var out BootstrapCVResponse
	if err := c.postInternal(ctx, c.aiHTTPClient, "/internal/cv/bootstrap", in, &out); err != nil {
		return nil, err
	}
	out.CV.Normalize()
	return &out, nil
}

func (c *Client) FetchJob(ctx context.Context, rawURL string) (*FetchJobResponse, error) {
	var out FetchJobResponse
	if err := c.postInternal(ctx, c.aiHTTPClient, "/internal/cv/fetch-job", FetchJobRequest{URL: rawURL}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) AssistCV(ctx context.Context, in AssistCVRequest) (*AssistCVResponse, error) {
	var out AssistCVResponse
	if err := c.postInternal(ctx, c.aiHTTPClient, "/internal/cv/assist", in, &out); err != nil {
		return nil, err
	}
	out.CV.Normalize()
	return &out, nil
}

func (c *Client) GenerateTailoredCV(ctx context.Context, in GenerateTailoredCVRequest) (*GenerateTailoredCVResponse, error) {
	var out GenerateTailoredCVResponse
	if err := c.postInternal(ctx, c.aiHTTPClient, "/internal/cv/generate-tailored", in, &out); err != nil {
		return nil, err
	}
	out.CV.Normalize()
	return &out, nil
}

func (c *Client) EmbedTexts(ctx context.Context, texts []string) (*EmbedResponse, error) {
	var out EmbedResponse
	if err := c.postInternal(ctx, c.httpClient, "/internal/embed", map[string]any{"texts": texts}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// StreamCopilot opens an SSE stream to the Python LangGraph Copilot endpoint.
// Caller is responsible for closing resp.Body.
func (c *Client) StreamCopilot(ctx context.Context, payload CopilotStreamRequest) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/copilot/stream", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("X-Internal-Token", c.internalToken)

	streamClient := &http.Client{Timeout: 90 * time.Second}
	resp, err := streamClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		resp.Body.Close()
		return nil, fmt.Errorf("copilot stream returned status %d: %s", resp.StatusCode, string(raw))
	}
	return resp, nil
}

// FormatPgVector encodes a float slice into pgvector's text format "[0.1,0.2,...]".
func FormatPgVector(vec []float32) string {
	if len(vec) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(len(vec) * 9)
	b.WriteByte('[')
	for i, v := range vec {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(v), 'f', 6, 32))
	}
	b.WriteByte(']')
	return b.String()
}

func (c *Client) postInternal(ctx context.Context, client *http.Client, path string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", c.internalToken)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("ai service %s returned status %d: %s", path, resp.StatusCode, string(raw))
	}

	return json.NewDecoder(resp.Body).Decode(out)
}
