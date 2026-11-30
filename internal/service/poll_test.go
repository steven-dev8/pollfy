package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"pollfy/internal/domain"
)

func ptr[T any](v T) *T { return &v }

type captureRepository struct{ poll domain.Poll }

func (r *captureRepository) Create(_ context.Context, p *domain.Poll) error { r.poll = *p; return nil }
func (r *captureRepository) WithPoll(context.Context, string, func(LockedPoll) error) error {
	panic("unused")
}

func TestCreateValidation(t *testing.T) {
	tests := []struct {
		name string
		edit func(*CreateInput)
	}{
		{"empty_question", func(in *CreateInput) { in.Question = "  " }},
		{"unknown_type", func(in *CreateInput) { in.Type = "other" }},
		{"too_few", func(in *CreateInput) { in.Options = in.Options[:1] }},
		{"too_many", func(in *CreateInput) { in.Options = make([]OptionInput, 11) }},
		{"empty_option", func(in *CreateInput) { in.Options[0].Text = ptr("  ") }},
		{"duplicate_case_space", func(in *CreateInput) { in.Options[1].Text = ptr(" a ") }},
		{"duplicate_unicode", func(in *CreateInput) { in.Options[0].Text = ptr("Σ"); in.Options[1].Text = ptr("ς") }},
		{"mixed_type", func(in *CreateInput) { in.Options[0].StartsAt = ptr(time.Now()) }},
		{"past_expiry", func(in *CreateInput) { in.ExpiresAt = ptr(time.Now().Add(-time.Second)) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := CreateInput{Question: " Question ", Type: "text", Options: []OptionInput{{Text: ptr(" A ")}, {Text: ptr("B")}}}
			tt.edit(&in)
			_, err := New(&captureRepository{}).Create(t.Context(), in)
			if !errors.Is(err, domain.ErrInvalid) {
				t.Fatalf("got %v", err)
			}
		})
	}
	r := &captureRepository{}
	created, err := New(r).Create(t.Context(), CreateInput{Question: " Question ", Type: "text", Options: []OptionInput{{Text: ptr(" A ")}, {Text: ptr("B")}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.poll.Question != "Question" || r.poll.Options[0].Text != "A" || !r.poll.Anonymous || r.poll.AllowMultiple || r.poll.ExpiresAt != nil {
		t.Fatalf("defaults/trim: %+v", r.poll)
	}
	if created.ID == created.AdminToken || len(created.AdminToken) != 43 || len(r.poll.AdminHash) != 32 || !isAdmin(r.poll, created.AdminToken) || isAdmin(r.poll, "wrong") {
		t.Fatal("invalid token handling")
	}
}

func TestScheduleValidation(t *testing.T) {
	start, _ := time.Parse(time.RFC3339Nano, "2027-02-01T15:00:00.123456789-03:00")
	end := start.Add(time.Hour)
	o, err := normalizeOption("schedule", OptionInput{StartsAt: &start, EndsAt: &end}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if o.StartsAt.Location() != time.UTC || o.StartsAt.Nanosecond() != 123456000 {
		t.Fatal("timestamps not normalized")
	}
	for _, in := range []OptionInput{
		{}, {Text: ptr("wrong"), StartsAt: &start}, {StartsAt: &start, EndsAt: &start}, {StartsAt: &end, EndsAt: &start},
		{StartsAt: ptr(start.UTC()), EndsAt: ptr(end.UTC())},
	} {
		if _, err := normalizeOption("schedule", in, []domain.Option{o}); !errors.Is(err, domain.ErrInvalid) {
			t.Fatalf("expected invalid for %+v, got %v", in, err)
		}
	}
	point, err := normalizeOption("schedule", OptionInput{StartsAt: &start}, []domain.Option{o})
	if err != nil || point.EndsAt != nil {
		t.Fatal("point and interval must coexist")
	}
	if _, err := normalizeOption("schedule", OptionInput{StartsAt: ptr(start.Add(-time.Nanosecond))}, []domain.Option{point}); !errors.Is(err, domain.ErrInvalid) {
		t.Fatal("duplicate at DB precision accepted")
	}
}

func TestPollTimezone(t *testing.T) {
	for _, zone := range []string{"", "America/New_York", "Asia/Tokyo", "UTC", "Local", "Mars/Olympus"} {
		t.Run(zone, func(t *testing.T) {
			repo := &captureRepository{}
			_, err := New(repo).Create(t.Context(), CreateInput{Question: "When?", Type: "text", Timezone: zone, Options: []OptionInput{{Text: ptr("A")}, {Text: ptr("B")}}})
			if zone == "Local" || zone == "Mars/Olympus" {
				if !errors.Is(err, domain.ErrInvalid) {
					t.Fatalf("expected invalid timezone: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			expected := zone
			if expected == "" {
				expected = "America/Sao_Paulo"
			}
			if repo.poll.Timezone != expected {
				t.Fatalf("got %q, want %q", repo.poll.Timezone, expected)
			}
		})
	}
}
