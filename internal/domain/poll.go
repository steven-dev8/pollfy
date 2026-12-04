package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound     = errors.New("enquete não encontrada")
	ErrInvalid      = errors.New("dados inválidos")
	ErrClosed       = errors.New("enquete encerrada ou expirada")
	ErrForbidden    = errors.New("resultados disponíveis após votar ou após o encerramento")
	ErrUnauthorized = errors.New("token de administração inválido")
)

type Option struct {
	ID       string     `json:"id"`
	Text     string     `json:"text,omitempty"`
	StartsAt *time.Time `json:"starts_at,omitempty"`
	EndsAt   *time.Time `json:"ends_at,omitempty"`
}

type Poll struct {
	Timezone             string     `json:"timezone"`
	ID                   string     `json:"id"`
	Question             string     `json:"question"`
	Type                 string     `json:"type"`
	Anonymous            bool       `json:"anonymous"`
	AllowMultiple        bool       `json:"allow_multiple"`
	AllowMultipleChoices bool       `json:"allow_multiple_choices"`
	ExpiresAt            *time.Time `json:"expires_at"`
	ClosedAt             *time.Time `json:"closed_at"`
	CreatedAt            time.Time  `json:"created_at"`
	Options              []Option   `json:"options"`
	AdminHash            []byte     `json:"-"`
}

func (p Poll) Status(now time.Time) string {
	if p.ClosedAt != nil {
		return "closed"
	}
	if p.ExpiresAt != nil && !now.Before(*p.ExpiresAt) {
		return "expired"
	}
	return "open"
}

type Vote struct {
	ID        int64    `json:"id"`
	OptionID  string   `json:"option_id,omitempty"`
	OptionIDs []string `json:"option_ids"`
	Name      *string  `json:"name,omitempty"`
}

type PollView struct {
	Poll
	Status       string `json:"status"`
	HasVoted     bool   `json:"has_voted"`
	Editable     bool   `json:"editable"`
	PreviousVote *Vote  `json:"previous_vote,omitempty"`
}

type OptionResult struct {
	Option
	Count int64     `json:"count"`
	Names *[]string `json:"names,omitempty"`
}

type Results struct {
	PollID  string         `json:"poll_id"`
	Status  string         `json:"status"`
	Total   int64          `json:"total"`
	Options []OptionResult `json:"options"`
}
