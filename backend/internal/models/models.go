package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// JSONColumn stores arbitrary JSON in a TEXT column.
type JSONColumn[T any] struct{ Value T }

func (j JSONColumn[T]) MarshalJSON() ([]byte, error) { return json.Marshal(j.Value) }
func (j *JSONColumn[T]) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, &j.Value) }

func (j JSONColumn[T]) ToDriver() (driver.Value, error) {
	b, err := json.Marshal(j.Value)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (j *JSONColumn[T]) FromScan(src any) error {
	if src == nil {
		var zero T
		j.Value = zero
		return nil
	}
	var data []byte
	switch v := src.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return errors.New("unsupported scan type for JSONColumn")
	}
	if len(data) == 0 {
		var zero T
		j.Value = zero
		return nil
	}
	return json.Unmarshal(data, &j.Value)
}

// --- Domain ---

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"` // admin | member
	CreatedAt    time.Time `json:"created_at"`
}

type Project struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	Name               string    `json:"name"`
	Slug               string    `json:"slug"`
	Platform           string    `json:"platform"` // javascript | node | python | go | other
	PublicKey          string    `json:"public_key"`
	NotificationChannelIDs []string `json:"notification_channel_ids"`
	CreatedAt          time.Time `json:"created_at"`

	// Computed at read-time:
	EventsLast24h *int `json:"events_last_24h,omitempty"`
	OpenIssues    *int `json:"open_issues,omitempty"`
}

type StackFrame struct {
	Function    string `json:"function"`
	Filename    string `json:"filename"`
	Lineno      int    `json:"lineno"`
	Colno       int    `json:"colno"`
	InApp       bool   `json:"in_app"`
	ContextLine string `json:"context_line,omitempty"`
}

type Breadcrumb struct {
	Timestamp time.Time              `json:"timestamp"`
	Type      string                 `json:"type"`     // navigation | http | console | user | custom
	Category  string                 `json:"category"`
	Message   string                 `json:"message,omitempty"`
	Data      map[string]any         `json:"data,omitempty"`
	Level     string                 `json:"level,omitempty"`
}

type EventException struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type EventUser struct {
	ID       string `json:"id,omitempty"`
	Email    string `json:"email,omitempty"`
	Username string `json:"username,omitempty"`
	IPAddr   string `json:"ip,omitempty"`
}

// Event is the raw payload from the SDK + metadata we add server-side.
type Event struct {
	ID          string             `json:"id"`
	ProjectID   string             `json:"project_id"`
	IssueID     string             `json:"issue_id"`
	Fingerprint string             `json:"fingerprint"`
	Platform    string             `json:"platform"`
	Release     string             `json:"release,omitempty"`
	Environment string             `json:"environment,omitempty"`
	Level       string             `json:"level"` // error | warning | info | fatal | debug
	Message     string             `json:"message,omitempty"`
	Exception   EventException     `json:"exception"`
	StackTrace  []StackFrame       `json:"stacktrace,omitempty"`
	Breadcrumbs []Breadcrumb       `json:"breadcrumbs,omitempty"`
	Tags        map[string]string  `json:"tags,omitempty"`
	Extra       map[string]any     `json:"extra,omitempty"`
	User        EventUser          `json:"user,omitempty"`
	ReceivedAt  time.Time          `json:"received_at"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

type Issue struct {
	ID          string    `json:"id"`
	ProjectID   string    `json:"project_id"`
	ProjectName string    `json:"project_name,omitempty"`
	Fingerprint string    `json:"fingerprint"`
	Title       string    `json:"title"`        // e.g. "TypeError: Cannot read property 'name' of null"
	Culprit     string    `json:"culprit"`      // "renderUser at src/components/User.tsx:42"
	Level       string    `json:"level"`
	Platform    string    `json:"platform"`
	Status      string    `json:"status"` // unresolved | resolved | ignored
	EventCount  int       `json:"event_count"`
	UserCount   int       `json:"user_count"`
	FirstSeen   time.Time `json:"first_seen"`
	LastSeen    time.Time `json:"last_seen"`

	// Cached AI explanation (if any).
	AIExplanation string     `json:"ai_explanation,omitempty"`
	AISuggestion  string     `json:"ai_suggestion,omitempty"`
	AIGeneratedAt *time.Time `json:"ai_generated_at,omitempty"`
}

type NotificationChannel struct {
	ID        string            `json:"id"`
	UserID    string            `json:"user_id"`
	Name      string            `json:"name"`
	Type      string            `json:"type"` // email | slack | telegram | webhook
	Config    map[string]any    `json:"config"`
	IsActive  bool              `json:"is_active"`
	CreatedAt time.Time         `json:"created_at"`
}
