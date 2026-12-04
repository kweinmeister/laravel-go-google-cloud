package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestGuestsCannotSubmitTickets(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/tickets", map[string]any{
		"subject": "Cannot sign in",
		"body":    "Password reset link expired immediately.",
	}).AssertUnauthorized()
}

func TestSubmittingATicketRequiresSubjectAndBody(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		PostJSON("/api/tickets", map[string]any{
			"subject": "",
			"body":    "",
		}).
		AssertInvalid("subject", "body")
}

func TestAuthenticatedUsersCreatePendingTicketsWithoutMassAssignment(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	queued := queuetest.New(client)

	res := client.ActingAs(&user).
		PostJSON("/api/tickets", map[string]any{
			"subject":  "Workouts not syncing from my watch",
			"body":     "My last three runs never showed up in the app.",
			"status":   "triaged",
			"priority": "urgent",
		}).
		AssertCreated()

	created := res.JSON[models.Ticket]()
	saved, err := model.Find[models.Ticket](client.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.UserID != user.ID {
		t.Errorf("user_id = %d, want %d", saved.UserID, user.ID)
	}
	if saved.Status != models.TicketStatusPending {
		t.Errorf("status = %q, want %q", saved.Status, models.TicketStatusPending)
	}
	if saved.Priority != nil {
		t.Errorf("priority = %v, want nil", saved.Priority)
	}
	if saved.Category != nil {
		t.Errorf("category = %v, want nil", saved.Category)
	}

	queued.AssertPushed(func(job queuetest.Job[jobs.TriageTicket]) bool {
		return job.Job.Ticket.ID == created.ID
	})
}

func TestGuestsCannotViewTickets(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)

	client.GetJSON(fmt.Sprintf("/api/tickets/%d", ticket.ID)).AssertUnauthorized()
}

func TestOwnersCanViewTheirTicket(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ticket := client.Create(factories.Ticket.For("user", owner))

	client.ActingAs(&owner).
		GetJSON(fmt.Sprintf("/api/tickets/%d", ticket.ID)).
		AssertOK().
		AssertJSON(map[string]any{
			"id":      ticket.ID,
			"subject": ticket.Subject,
			"status":  "pending",
		})
}

func TestUsersCannotViewAnotherUsersTicket(t *testing.T) {
	client := tests.New(t)
	other := client.Create(factories.User)
	ticket := client.Create(factories.Ticket)

	client.ActingAs(&other).
		GetJSON(fmt.Sprintf("/api/tickets/%d", ticket.ID)).
		AssertNotFound()
}
