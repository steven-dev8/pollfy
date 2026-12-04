package handler

import (
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"pollfy/internal/service"
)

// time.Time.UnmarshalJSON accepts a few non-RFC3339 variants (comma fractions,
// one-digit hours and overflowing offset components). Keep the HTTP contract strict.
var rfc3339 = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]([01]\d|2[0-3]):[0-5]\d)$`)

type jsonTime struct{ time.Time }

func (v *jsonTime) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	if !rfc3339.MatchString(text) {
		return fmt.Errorf("data deve estar em RFC 3339 com offset ou Z")
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return err
	}
	v.Time = parsed
	return nil
}

func timeValue(v *jsonTime) *time.Time {
	if v == nil {
		return nil
	}
	return &v.Time
}

type createRequest struct {
	Timezone             string    `json:"timezone"`
	Question             string    `json:"question"`
	Type                 string    `json:"type"`
	Anonymous            *bool     `json:"anonymous"`
	AllowMultiple        bool      `json:"allow_multiple"`
	AllowMultipleChoices bool      `json:"allow_multiple_choices"`
	ExpiresAt            *jsonTime `json:"expires_at"`
	Options              []struct {
		Text     *string   `json:"text"`
		StartsAt *jsonTime `json:"starts_at"`
		EndsAt   *jsonTime `json:"ends_at"`
	} `json:"options"`
}

func (r createRequest) input() service.CreateInput {
	in := service.CreateInput{Timezone: r.Timezone, Question: r.Question, Type: r.Type, Anonymous: r.Anonymous, AllowMultiple: r.AllowMultiple, AllowMultipleChoices: r.AllowMultipleChoices, ExpiresAt: timeValue(r.ExpiresAt)}
	for _, o := range r.Options {
		in.Options = append(in.Options, service.OptionInput{Text: o.Text, StartsAt: timeValue(o.StartsAt), EndsAt: timeValue(o.EndsAt)})
	}
	return in
}
