package store

import (
	"echo-ticket-api/internal/models"
	"sort"
	"strings"
	"sync"
	"time"
)

type TicketStore interface {
	List(status, priority string) []models.Ticket
	Get(id int) (models.Ticket, bool)
	Create(input models.CreateTicketInput) models.Ticket
	Update(id int, input models.UpdateTicketInput) (models.Ticket, bool)
	UpdateStatus(id int, status string) (models.Ticket, bool)
	Delete(id int) bool
}

type MemoryStore struct {
	tickets map[int]models.Ticket
	nextID int
	mu sync.Mutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
        nextID:  1,
		tickets: make(map[int]models.Ticket),
	}
}

func (s *MemoryStore) List(status, priority string) []models.Ticket {
	s.mu.Lock()
	defer s.mu.Unlock()

	status = strings.ToLower(strings.TrimSpace(status))
	priority = strings.ToLower(strings.TrimSpace(priority))

	result := make([]models.Ticket, 0, len(s.tickets))

	for _, ticket := range s.tickets {
		if status != "" && strings.ToLower(ticket.Status) != status {
			continue
		}
		if priority != "" && strings.ToLower(ticket.Priority) != priority {
			continue
		}
		result = append(result, ticket)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

func (s *MemoryStore) Get(id int) (models.Ticket, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ticket, ok := s.tickets[id]
	return ticket, ok
}

func (s *MemoryStore) Create(input models.CreateTicketInput) models.Ticket {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()

	ticket := models.Ticket{
		ID: s.nextID,
		Title: input.Title,
		Description: input.Description,
		Status: input.Status,
		Priority: input.Priority,
		Assignee: input.Assignee,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.nextID++
	s.tickets[ticket.ID] = ticket
	return ticket
}

func (s *MemoryStore) Update(id int, input models.UpdateTicketInput) (models.Ticket, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.tickets[id]
	if !ok {
		return models.Ticket{}, false
	}

	updated := models.Ticket{
		ID:          existing.ID,
		Title:       input.Title,
		Description: input.Description,
		Status:      input.Status,
		Priority:    input.Priority,
		Assignee:    input.Assignee,
		CreatedAt:   existing.CreatedAt,
		UpdatedAt:   time.Now().UTC(),
	}

	s.tickets[id] = updated
	return updated, true
}

func (s *MemoryStore) UpdateStatus(id int, status string) (models.Ticket, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.tickets[id]
	if !ok {
		return models.Ticket{}, false
	}

	existing.Status = status
	existing.UpdatedAt = time.Now().UTC()

	s.tickets[id] = existing
	return existing, true
}

func (s *MemoryStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.tickets[id]
	if !ok {
		return false
	}

	delete(s.tickets, id)
	return true
}