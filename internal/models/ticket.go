package models

import "time"

type Ticket struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	Assignee    string    `json:"assignee"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateTicketInput struct {
	Title       string `json:"title" validate:"required,min=3,max=120"`
	Description string `json:"description" validate:"required,min=10,max=1000"`
	Status      string `json:"status" validate:"required,oneof=open in_progress closed"`
	Priority    string `json:"priority" validate:"required,oneof=low medium high"`
	Assignee    string `json:"assignee" validate:"omitempty,max=80"`
}

type UpdateTicketInput struct {
	Title       string `json:"title" validate:"omitempty,min=3,max=120"`
	Description string `json:"description" validate:"omitempty,min=10,max=1000"`
	Status      string `json:"status" validate:"omitempty,oneof=open in_progress closed"`
	Priority    string `json:"priority" validate:"omitempty,oneof=low medium high"`
	Assignee    string `json:"assignee" validate:"omitempty,max=80"`
}

type UpdateStatusInput struct {
	Status string `json:"status" validate:"required,oneof=open in_progress closed"`
}