//go:build integration

package feature_test

import (
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestTriageJobCallsLiveGeminiPlatform(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket.State(func(_ *factory.Faker, tk *models.Ticket) {
		tk.Subject = "Smartwatch stopped syncing workouts after update"
		tk.Body = "Since the latest app update, none of my runs or rides from the past week have synced from my watch."
	}))

	client.Attempt(jobs.TriageTicket{Ticket: ticket}).AssertSucceeded()

	updated, err := model.Find[models.Ticket](client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.TicketStatusTriaged {
		t.Errorf("status = %q, want %q", updated.Status, models.TicketStatusTriaged)
	}
}
