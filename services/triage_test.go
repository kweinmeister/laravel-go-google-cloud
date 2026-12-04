package services

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"app/models"
)

func TestParseDecision(t *testing.T) {
	t.Parallel()

	raw := "  \n" +
		`{"priority":"high","category":"bug","summary":"Workout history fails to sync from wearable."}` +
		"\n "

	decision, err := ParseDecision(raw)
	if err != nil {
		t.Fatalf("ParseDecision(%q) unexpected error: %v", raw, err)
	}

	if decision.Priority != models.TicketPriorityHigh {
		t.Errorf("priority = %q, want %q", decision.Priority, models.TicketPriorityHigh)
	}
	if decision.Category != models.TicketCategoryBug {
		t.Errorf("category = %q, want %q", decision.Category, models.TicketCategoryBug)
	}
	wantSummary := "Workout history fails to sync from wearable."
	if decision.Summary != wantSummary {
		t.Errorf("summary = %q, want %q", decision.Summary, wantSummary)
	}
}

func TestParseDecision_InvalidInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
	}{
		{
			name: "unknown fields",
			raw:  `{"priority":"low","category":"bug","summary":"Workout timer skips intervals.","extra":"unexpected"}`,
		},
		{
			name: "missing fields",
			raw:  `{"priority":"medium","category":"account"}`,
		},
		{
			name: "unknown enum value",
			raw:  `{"priority":"super_duper_urgent","category":"security","summary":"Invalid enum."}`,
		},
		{
			name: "markdown fenced JSON",
			raw:  "```json\n{\"priority\":\"low\",\"category\":\"bug\",\"summary\":\"Wrapped in fences.\"}\n```",
		},
		{
			name: "summary exceeds max length",
			raw:  `{"priority":"low","category":"bug","summary":"` + strings.Repeat("a", maxSummaryLength+1) + `"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := ParseDecision(tt.raw)
			if !errors.Is(err, ErrInvalidOutput) {
				t.Errorf("ParseDecision(%q) err = %v, want %v", tt.raw, err, ErrInvalidOutput)
			}
		})
	}

	t.Run("preserves json syntax error cause", func(t *testing.T) {
		t.Parallel()

		_, err := ParseDecision("not-json")
		var syntaxErr *json.SyntaxError
		if !errors.Is(err, ErrInvalidOutput) || !errors.As(err, &syntaxErr) {
			t.Errorf("ParseDecision(%q) err = %v, want ErrInvalidOutput wrapping *json.SyntaxError", "not-json", err)
		}
	})
}

func TestToStrings(t *testing.T) {
	t.Parallel()

	wantPriorities := []string{"low", "medium", "high", "urgent"}
	if got := toStrings(models.TicketPriorities); !slices.Equal(got, wantPriorities) {
		t.Errorf("toStrings(TicketPriorities) = %v, want %v", got, wantPriorities)
	}

	wantCategories := []string{"billing", "bug", "security", "feature_request", "account"}
	if got := toStrings(models.TicketCategories); !slices.Equal(got, wantCategories) {
		t.Errorf("toStrings(TicketCategories) = %v, want %v", got, wantCategories)
	}
}
