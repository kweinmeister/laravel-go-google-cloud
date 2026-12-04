package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
)

type TriageTicket struct {
	Ticket models.Ticket `queue:"model"`
}

func (TriageTicket) JobOptions() queue.Options {
	return queue.Options{
		Queue:   "default",
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
		Timeout: 60 * time.Second,
	}
}

func (j TriageTicket) Handle(ctx context.Context) error {
	triager := services.From(ctx).Triager
	decision, err := triager.Triage(ctx, j.Ticket.Subject, j.Ticket.Body)
	if errors.Is(err, services.ErrInvalidOutput) {
		slog.WarnContext(
			ctx,
			"Model returned invalid triage JSON; routing ticket to manual review",
			"ticket_id",
			j.Ticket.ID,
			"error",
			err,
		)
		return j.routeToReview(ctx)
	}
	if err != nil {
		return err
	}

	return model.Update(ctx, &j.Ticket, db.Values{
		"status":   models.TicketStatusTriaged,
		"priority": decision.Priority,
		"category": decision.Category,
		"summary":  decision.Summary,
	})
}

func (j TriageTicket) Failed(ctx context.Context, err error) error {
	slog.ErrorContext(
		ctx,
		"Triage job exhausted retries; routing ticket to manual review",
		"ticket_id",
		j.Ticket.ID,
		"error",
		err,
	)
	return j.routeToReview(ctx)
}

func (j TriageTicket) routeToReview(ctx context.Context) error {
	return model.Update(ctx, &j.Ticket, db.Values{
		"status": models.TicketStatusNeedsReview,
	})
}
