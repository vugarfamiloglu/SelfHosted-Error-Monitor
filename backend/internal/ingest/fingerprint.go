package ingest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/sentinel/backend/internal/models"
)

// Compute the fingerprint for an event. Two events with the same fingerprint
// belong to the same Issue. The recipe:
//
//   sha256(error_type + "|" + first_in_app_frame.function + "@" + first_in_app_frame.file)
//
// Falling back gracefully when in-app frames are missing.
func Fingerprint(ev *models.Event) string {
	parts := []string{strings.TrimSpace(ev.Exception.Type)}
	if parts[0] == "" {
		parts[0] = "UnknownError"
	}

	frame := topInAppFrame(ev.StackTrace)
	if frame != nil {
		parts = append(parts, frame.Function+"@"+frame.Filename)
	} else if len(ev.StackTrace) > 0 {
		// No in-app frames — use the top frame as a fallback so we still group.
		f := ev.StackTrace[0]
		parts = append(parts, f.Function+"@"+f.Filename)
	} else {
		// No stack at all — fall back to the error message.
		parts = append(parts, strings.TrimSpace(ev.Exception.Value))
	}

	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:])
}

// Title for the Issue list — short, scannable.
func IssueTitle(ev *models.Event) string {
	t := strings.TrimSpace(ev.Exception.Type)
	v := strings.TrimSpace(ev.Exception.Value)
	if t != "" && v != "" {
		return t + ": " + truncate(v, 200)
	}
	if t != "" {
		return t
	}
	if v != "" {
		return truncate(v, 200)
	}
	if msg := strings.TrimSpace(ev.Message); msg != "" {
		return truncate(msg, 200)
	}
	return "Unknown error"
}

// Culprit — where the error happened, in human form.
func Culprit(ev *models.Event) string {
	frame := topInAppFrame(ev.StackTrace)
	if frame == nil && len(ev.StackTrace) > 0 {
		f := ev.StackTrace[0]
		frame = &f
	}
	if frame == nil {
		return ""
	}
	fn := frame.Function
	if fn == "" {
		fn = "<anonymous>"
	}
	if frame.Filename == "" {
		return fn
	}
	if frame.Lineno > 0 {
		return fmt.Sprintf("%s at %s:%d", fn, frame.Filename, frame.Lineno)
	}
	return fmt.Sprintf("%s at %s", fn, frame.Filename)
}

func topInAppFrame(frames []models.StackFrame) *models.StackFrame {
	for i := range frames {
		if frames[i].InApp {
			return &frames[i]
		}
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
