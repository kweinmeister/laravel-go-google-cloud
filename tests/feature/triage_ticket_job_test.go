package feature_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

type fakeTriager struct {
	payload     string
	providerErr error
}

func (f fakeTriager) Triage(_ context.Context, _, _ string) (services.TriageDecision, error) {
	if f.providerErr != nil {
		return services.TriageDecision{}, fmt.Errorf("%w: %w", services.ErrProvider, f.providerErr)
	}

	return services.ParseDecision(f.payload)
}

func TestTriageJobUpdatesTicketFromValidGeminiJSON(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	services.From(client.Context()).Triager = fakeTriager{
		payload: `{"priority":"urgent","category":"account","summary":"Member cannot freeze their plan while traveling."}`,
	}

	client.Attempt(jobs.TriageTicket{Ticket: ticket}).AssertSucceeded()

	updated, err := model.Find[models.Ticket](client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.TicketStatusTriaged {
		t.Errorf("status = %q, want %q", updated.Status, models.TicketStatusTriaged)
	}
	if updated.Priority == nil || *updated.Priority != models.TicketPriorityUrgent {
		t.Errorf("priority = %v, want urgent", updated.Priority)
	}
	if updated.Category == nil || *updated.Category != models.TicketCategoryAccount {
		t.Errorf("category = %v, want account", updated.Category)
	}
	wantSummary := "Member cannot freeze their plan while traveling."
	if updated.Summary == nil || *updated.Summary != wantSummary {
		t.Errorf("summary = %v, want %q", updated.Summary, wantSummary)
	}
}

func TestTriageJobRoutesHallucinatedEnumValuesToNeedsReview(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	services.From(client.Context()).Triager = fakeTriager{
		payload: `{"priority":"super_duper_urgent","category":"security","summary":"Invalid enum test."}`,
	}

	client.Attempt(jobs.TriageTicket{Ticket: ticket}).AssertSucceeded()

	updated, err := model.Find[models.Ticket](client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.TicketStatusNeedsReview {
		t.Errorf("status = %q, want %q", updated.Status, models.TicketStatusNeedsReview)
	}
	if updated.Priority != nil || updated.Category != nil {
		t.Errorf("priority = %v, category = %v, want nil, nil", updated.Priority, updated.Category)
	}
}

func TestTriageJobFailsOnProviderErrorAndLeavesTicketPending(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	services.From(client.Context()).Triager = fakeTriager{
		providerErr: errors.New("transient upstream 503"),
	}

	client.Attempt(jobs.TriageTicket{Ticket: ticket}).AssertFailed()

	unchanged, err := model.Find[models.Ticket](client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged.Status != models.TicketStatusPending {
		t.Errorf("status = %q, want %q", unchanged.Status, models.TicketStatusPending)
	}
}

func TestTriageJobFailedHookRoutesTicketToNeedsReview(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)

	if err := (jobs.TriageTicket{Ticket: ticket}).Failed(client.Context(), errors.New("exhausted retries")); err != nil {
		t.Fatal(err)
	}

	updated, err := model.Find[models.Ticket](client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.TicketStatusNeedsReview {
		t.Errorf("status = %q, want %q", updated.Status, models.TicketStatusNeedsReview)
	}
}
