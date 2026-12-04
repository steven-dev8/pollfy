package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"
	"unicode/utf8"

	"pollfy/internal/domain"
)

// LockedPoll is a transaction holding the poll row lock until the callback ends.
// Every vote and close operation must participate in this protocol.
type LockedPoll interface {
	Poll() domain.Poll
	Now() time.Time
	PreviousVote(context.Context, string) (*domain.Vote, error)
	SaveVote(context.Context, string, []string, *string) (domain.Vote, error)
	Results(context.Context) (domain.Results, error)
	Close(context.Context) error
}

type Repository interface {
	Create(context.Context, *domain.Poll) error
	WithPoll(context.Context, string, func(LockedPoll) error) error
}

type Service struct{ repo Repository }

func New(repo Repository) *Service { return &Service{repo: repo} }

type CreateInput struct {
	Timezone             string        `json:"timezone"`
	Question             string        `json:"question"`
	Type                 string        `json:"type"`
	Anonymous            *bool         `json:"anonymous"`
	AllowMultiple        bool          `json:"allow_multiple"`
	AllowMultipleChoices bool          `json:"allow_multiple_choices"`
	ExpiresAt            *time.Time    `json:"expires_at"`
	Options              []OptionInput `json:"options"`
}

type OptionInput struct {
	Text     *string    `json:"text"`
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
}

type Created struct {
	ID         string `json:"id"`
	AdminToken string `json:"admin_token"`
}

type VoteInput struct {
	OptionID  string   `json:"option_id"`
	OptionIDs []string `json:"option_ids"`
	Name      *string  `json:"name"`
}

func RandomID(bytes int) string {
	b := make([]byte, bytes)
	// crypto/rand.Read always fills the buffer; an OS entropy failure is fatal.
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func invalid(message string) error { return fmt.Errorf("%w: %s", domain.ErrInvalid, message) }

func (s *Service) Create(ctx context.Context, in CreateInput) (Created, error) {
	p := domain.Poll{ID: RandomID(16), Question: strings.TrimSpace(in.Question), Type: in.Type,
		Anonymous: true, AllowMultiple: in.AllowMultiple, AllowMultipleChoices: in.AllowMultipleChoices, ExpiresAt: in.ExpiresAt}
	p.Timezone = in.Timezone
	if p.Timezone == "" {
		p.Timezone = "America/Sao_Paulo"
	}
	if p.Timezone == "Local" || !strings.Contains(p.Timezone, "/") && p.Timezone != "UTC" {
		return Created{}, invalid("timezone deve ser um identificador IANA")
	}
	if _, err := time.LoadLocation(p.Timezone); err != nil {
		return Created{}, invalid("timezone inválido")
	}
	if in.Anonymous != nil {
		p.Anonymous = *in.Anonymous
	}
	if p.Question == "" || utf8.RuneCountInString(p.Question) > 500 {
		return Created{}, invalid("question deve ter entre 1 e 500 caracteres")
	}
	if p.Type != "text" && p.Type != "schedule" {
		return Created{}, invalid("type deve ser text ou schedule")
	}
	if len(in.Options) < 2 || len(in.Options) > 10 {
		return Created{}, invalid("informe de 2 a 10 opções")
	}
	if p.ExpiresAt != nil && !p.ExpiresAt.After(time.Now()) {
		return Created{}, invalid("expires_at deve estar no futuro")
	}
	for _, input := range in.Options {
		o, err := normalizeOption(p.Type, input, p.Options)
		if err != nil {
			return Created{}, err
		}
		p.Options = append(p.Options, o)
	}
	token := RandomID(32)
	hash := sha256.Sum256([]byte(token))
	p.AdminHash = hash[:]
	if err := s.repo.Create(ctx, &p); err != nil {
		return Created{}, err
	}
	return Created{ID: p.ID, AdminToken: token}, nil
}

func normalizeOption(kind string, in OptionInput, previous []domain.Option) (domain.Option, error) {
	o := domain.Option{ID: RandomID(16)}
	if kind == "text" {
		if in.Text == nil || in.StartsAt != nil || in.EndsAt != nil {
			return o, invalid("opção text exige somente text")
		}
		o.Text = strings.TrimSpace(*in.Text)
		if o.Text == "" || utf8.RuneCountInString(o.Text) > 300 {
			return o, invalid("text deve ter entre 1 e 300 caracteres")
		}
		for _, other := range previous {
			if strings.EqualFold(o.Text, other.Text) {
				return o, invalid("opções duplicadas")
			}
		}
		return o, nil
	}
	if in.Text != nil || in.StartsAt == nil {
		return o, invalid("opção schedule exige starts_at e não aceita text")
	}
	// PostgreSQL timestamps have microsecond precision. Canonicalize before
	// comparing so distinct input nanoseconds cannot create identical stored options.
	start := in.StartsAt.UTC().Truncate(time.Microsecond)
	o.StartsAt = &start
	if in.EndsAt != nil {
		end := in.EndsAt.UTC().Truncate(time.Microsecond)
		if !end.After(start) {
			return o, invalid("ends_at deve ser posterior a starts_at")
		}
		o.EndsAt = &end
	}
	for _, other := range previous {
		if start.Equal(*other.StartsAt) && ((o.EndsAt == nil && other.EndsAt == nil) ||
			(o.EndsAt != nil && other.EndsAt != nil && o.EndsAt.Equal(*other.EndsAt))) {
			return o, invalid("opções duplicadas")
		}
	}
	return o, nil
}

func (s *Service) Get(ctx context.Context, id, browser string) (domain.PollView, error) {
	var out domain.PollView
	err := s.repo.WithPoll(ctx, id, func(tx LockedPoll) error {
		p := tx.Poll()
		previous, err := tx.PreviousVote(ctx, browser)
		if err != nil {
			return err
		}
		out = domain.PollView{Poll: p, Status: p.Status(tx.Now()), HasVoted: previous != nil}
		out.Editable = !p.AllowMultiple && out.Status == "open"
		if out.Editable {
			out.PreviousVote = previous
		}
		return nil
	})
	return out, err
}

func (s *Service) Vote(ctx context.Context, id, browser string, in VoteInput) (domain.Vote, error) {
	var out domain.Vote
	if browser == "" {
		return out, invalid("consulte a enquete para receber o cookie antes de votar")
	}
	err := s.repo.WithPoll(ctx, id, func(tx LockedPoll) error {
		p := tx.Poll()
		if p.Status(tx.Now()) != "open" {
			return domain.ErrClosed
		}
		options := in.OptionIDs
		if in.OptionID != "" {
			if in.OptionIDs != nil {
				return invalid("informe option_id ou option_ids, não ambos")
			}
			options = []string{in.OptionID}
		}
		if len(options) == 0 || len(options) > len(p.Options) {
			return invalid("selecione de 1 ao total de opções da enquete")
		}
		if !p.AllowMultipleChoices && len(options) != 1 {
			return invalid("esta enquete permite apenas uma opção por voto")
		}
		selected := make(map[string]bool, len(options))
		for _, id := range options {
			if selected[id] {
				return invalid("opções de voto duplicadas")
			}
			selected[id] = true
		}
		// Persist selections in poll order, independent of request order.
		ordered := make([]string, 0, len(options))
		for _, o := range p.Options {
			if selected[o.ID] {
				ordered = append(ordered, o.ID)
			}
		}
		if len(ordered) != len(options) {
			return invalid("option_id não pertence a esta enquete")
		}
		var name *string
		if !p.Anonymous {
			if in.Name == nil {
				return invalid("name é obrigatório")
			}
			n := strings.TrimSpace(*in.Name)
			if n == "" || utf8.RuneCountInString(n) > 100 || strings.ContainsFunc(n, unicode.IsControl) {
				return invalid("name deve ter de 1 a 100 caracteres, sem caracteres de controle")
			}
			name = &n
		}
		var err error
		out, err = tx.SaveVote(ctx, browser, ordered, name)
		return err
	})
	return out, err
}

func isAdmin(p domain.Poll, token string) bool {
	if token == "" {
		return false
	}
	hash := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(p.AdminHash, hash[:]) == 1
}

func (s *Service) Results(ctx context.Context, id, browser, token string) (domain.Results, error) {
	var out domain.Results
	err := s.repo.WithPoll(ctx, id, func(tx LockedPoll) error {
		p := tx.Poll()
		// An explicit administration credential must be valid even if the browser
		// has voted or the results are public. The admin UI can then verify access
		// without confusing voter visibility with administrative authorization.
		if token != "" && !isAdmin(p, token) {
			return domain.ErrUnauthorized
		}
		if p.Status(tx.Now()) == "open" && !isAdmin(p, token) {
			previous, err := tx.PreviousVote(ctx, browser)
			if err != nil {
				return err
			}
			if previous == nil {
				return domain.ErrForbidden
			}
		}
		var err error
		out, err = tx.Results(ctx)
		out.Status = p.Status(tx.Now())
		return err
	})
	return out, err
}

func (s *Service) Close(ctx context.Context, id, token string) error {
	return s.repo.WithPoll(ctx, id, func(tx LockedPoll) error {
		if !isAdmin(tx.Poll(), token) {
			return domain.ErrUnauthorized
		}
		return tx.Close(ctx)
	})
}
