package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sentinel/backend/internal/config"
	"github.com/sentinel/backend/internal/models"
)

// Client talks to the Anthropic Messages API to explain an error and
// suggest a likely fix. It's optional — if no API key is configured,
// every method returns ErrNotConfigured and the dashboard simply doesn't
// show the "Explain" button.
type Client struct {
	apiKey string
	model  string
	http   *http.Client
}

var ErrNotConfigured = errors.New("AI is not configured (set ANTHROPIC_API_KEY)")

func NewClient(cfg *config.Config) *Client {
	return &Client{
		apiKey: cfg.AnthropicAPIKey,
		model:  cfg.AnthropicModel,
		http:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Enabled() bool { return c.apiKey != "" }

type Explanation struct {
	Summary    string `json:"summary"`
	Diagnosis  string `json:"diagnosis"`
	Suggestion string `json:"suggestion"`
}

// Explain asks Claude what likely caused this error and how to fix it,
// using a single structured prompt that returns Markdown.
func (c *Client) Explain(ctx context.Context, issue *models.Issue, latestEvent *models.Event) (*Explanation, error) {
	if !c.Enabled() {
		return nil, ErrNotConfigured
	}
	prompt := buildPrompt(issue, latestEvent)

	body := map[string]any{
		"model":      c.model,
		"max_tokens": 800,
		"system":     systemPrompt,
		"messages": []map[string]any{
			{"role": "user", "content": prompt},
		},
	}
	bodyBytes, _ := json.Marshal(body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.anthropic.com/v1/messages", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("anthropic error %d: %s", resp.StatusCode, string(raw))
	}

	var apiResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &apiResp); err != nil {
		return nil, err
	}
	if len(apiResp.Content) == 0 || apiResp.Content[0].Text == "" {
		return nil, errors.New("empty response from anthropic")
	}
	text := apiResp.Content[0].Text

	// The system prompt asks for clearly-delimited sections so we don't have
	// to fight the model's freeform output.
	exp := parseExplanation(text)
	return exp, nil
}

const systemPrompt = `You are a senior engineer triaging a production exception captured by an error monitoring system. Be concise, direct, and concrete. Reply with EXACTLY three sections in this order, each starting on its own line:

## Summary
One sentence: what happened, in plain English.

## Diagnosis
Two to four sentences: the most likely root cause based on the error type, message, and stack trace. Cite the specific frame or value that drives your conclusion.

## Suggested fix
A bullet list (max 4 bullets) of concrete next steps the developer should try, ordered by likelihood. If a code change is needed, show a minimal snippet.

Do not pad. Do not hedge. Do not add greetings or sign-offs.`

func buildPrompt(issue *models.Issue, ev *models.Event) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Project platform: %s\n", issue.Platform)
	fmt.Fprintf(&b, "Issue title: %s\n", issue.Title)
	fmt.Fprintf(&b, "Culprit: %s\n", issue.Culprit)
	fmt.Fprintf(&b, "Seen %d times since %s.\n\n", issue.EventCount, issue.FirstSeen.Format(time.RFC3339))

	if ev != nil {
		fmt.Fprintf(&b, "Exception: %s: %s\n", ev.Exception.Type, ev.Exception.Value)
		if ev.Release != "" {
			fmt.Fprintf(&b, "Release: %s\n", ev.Release)
		}
		if ev.Environment != "" {
			fmt.Fprintf(&b, "Environment: %s\n", ev.Environment)
		}
		if len(ev.StackTrace) > 0 {
			b.WriteString("\nStack trace (most recent first):\n")
			for i, f := range ev.StackTrace {
				if i >= 12 {
					break
				}
				marker := " "
				if f.InApp {
					marker = "*"
				}
				fmt.Fprintf(&b, "%s %s at %s:%d\n", marker, def(f.Function, "<anonymous>"), f.Filename, f.Lineno)
				if f.ContextLine != "" {
					fmt.Fprintf(&b, "    > %s\n", strings.TrimSpace(f.ContextLine))
				}
			}
			b.WriteString("(* = in-app frame)\n")
		}
		if len(ev.Breadcrumbs) > 0 {
			b.WriteString("\nBreadcrumbs (most recent last):\n")
			start := 0
			if len(ev.Breadcrumbs) > 8 {
				start = len(ev.Breadcrumbs) - 8
			}
			for _, bc := range ev.Breadcrumbs[start:] {
				data, _ := json.Marshal(bc.Data)
				fmt.Fprintf(&b, "- [%s] %s %s %s\n",
					bc.Timestamp.Format("15:04:05"), bc.Category, def(bc.Message, ""), string(data))
			}
		}
	}
	return b.String()
}

func def(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func parseExplanation(text string) *Explanation {
	exp := &Explanation{}
	sections := splitSections(text)
	for k, v := range sections {
		switch strings.ToLower(k) {
		case "summary":
			exp.Summary = strings.TrimSpace(v)
		case "diagnosis":
			exp.Diagnosis = strings.TrimSpace(v)
		case "suggested fix", "fix", "suggestion":
			exp.Suggestion = strings.TrimSpace(v)
		}
	}
	// Fallbacks if the model went off-script.
	if exp.Summary == "" && exp.Diagnosis == "" {
		exp.Diagnosis = strings.TrimSpace(text)
	}
	return exp
}

func splitSections(text string) map[string]string {
	out := map[string]string{}
	lines := strings.Split(text, "\n")
	curHeader := ""
	var buf strings.Builder
	flush := func() {
		if curHeader != "" {
			out[curHeader] = buf.String()
		}
		buf.Reset()
	}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "**") {
			flush()
			curHeader = strings.TrimSpace(strings.Trim(strings.TrimPrefix(trimmed, "##"), "* :"))
			continue
		}
		buf.WriteString(line)
		buf.WriteString("\n")
	}
	flush()
	return out
}
