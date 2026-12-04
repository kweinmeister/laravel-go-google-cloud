package tickets

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

type StoreTicket struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (f *StoreTicket) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Max(160)),
		rule.Field(&f.Body, rule.Required, rule.Max(4000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTicket]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	ticket := models.Ticket{
		UserID:  user.ID,
		Subject: form.Subject,
		Body:    form.Body,
	}
	if err := model.Create(r, &ticket); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.TriageTicket{Ticket: ticket}); err != nil {
		return web.Fail(err)
	}

	return web.Created(ticket)
}

func Show(r *web.Request) *web.Response {
	ticket, err := model.FromRoute[models.Ticket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(ticket)
}
