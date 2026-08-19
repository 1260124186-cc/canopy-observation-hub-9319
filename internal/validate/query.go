package validate

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func ContextError(ctx context.Context) error     { return ctx.Err() }
func IsContextCanceled(ctx context.Context) bool { return ctx.Err() != nil }

type DateWindow struct {
	From time.Time
	To   time.Time
}

func ParseDateWindow(fromText, toText string) (DateWindow, error) {
	var window DateWindow
	var err error
	if strings.TrimSpace(fromText) != "" {
		window.From, err = time.Parse("2006-01-02", fromText)
		if err != nil {
			return DateWindow{}, fmt.Errorf("invalid from date: %w", err)
		}
	}
	if strings.TrimSpace(toText) != "" {
		window.To, err = time.Parse("2006-01-02", toText)
		if err != nil {
			return DateWindow{}, fmt.Errorf("invalid to date: %w", err)
		}
		window.To = window.To.Add(24 * time.Hour)
	}
	if !window.From.IsZero() && !window.To.IsZero() && !window.From.Before(window.To) {
		return DateWindow{}, fmt.Errorf("from date must precede to date")
	}
	return window, nil
}
func IsWithin(value time.Time, window DateWindow) bool {
	if !window.From.IsZero() && value.Before(window.From) {
		return false
	}
	if !window.To.IsZero() && !value.Before(window.To) {
		return false
	}
	return true
}
func NormalizeCode(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func NormalizeTags(values []string) []string {
	result := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		tag := strings.ToLower(strings.TrimSpace(value))
		if tag != "" && !seen[tag] {
			seen[tag] = true
			result = append(result, tag)
		}
	}
	return result
}
func RequireOneOf(value string, allowed ...string) error {
	for _, candidate := range allowed {
		if value == candidate {
			return nil
		}
	}
	return fmt.Errorf("value %q is not allowed", value)
}
