package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
)

type TicketStatus string

const (
	TicketStatusPending     TicketStatus = "pending"
	TicketStatusTriaged     TicketStatus = "triaged"
	TicketStatusNeedsReview TicketStatus = "needs_review"
)

type TicketPriority string

const (
	TicketPriorityLow    TicketPriority = "low"
	TicketPriorityMedium TicketPriority = "medium"
	TicketPriorityHigh   TicketPriority = "high"
	TicketPriorityUrgent TicketPriority = "urgent"
)

var TicketPriorities = []TicketPriority{
	TicketPriorityLow,
	TicketPriorityMedium,
	TicketPriorityHigh,
	TicketPriorityUrgent,
}

func (p TicketPriority) IsValid() bool {
	return slices.Contains(TicketPriorities, p)
}

type TicketCategory string

const (
	TicketCategoryBilling        TicketCategory = "billing"
	TicketCategoryBug            TicketCategory = "bug"
	TicketCategorySecurity       TicketCategory = "security"
	TicketCategoryFeatureRequest TicketCategory = "feature_request"
	TicketCategoryAccount        TicketCategory = "account"
)

var TicketCategories = []TicketCategory{
	TicketCategoryBilling,
	TicketCategoryBug,
	TicketCategorySecurity,
	TicketCategoryFeatureRequest,
	TicketCategoryAccount,
}

func (c TicketCategory) IsValid() bool {
	return slices.Contains(TicketCategories, c)
}

type Ticket struct {
	ID        int64           `json:"id"`
	UserID    int64           `json:"user_id"`
	Subject   string          `json:"subject"`
	Body      string          `json:"body"`
	Status    TicketStatus    `json:"status" db:",default"`
	Priority  *TicketPriority `json:"priority"`
	Category  *TicketCategory `json:"category"`
	Summary   *string         `json:"summary"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}

func ViewTicket(ticket *Ticket) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != ticket.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
