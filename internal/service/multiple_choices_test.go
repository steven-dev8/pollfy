package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"pollfy/internal/domain"
)

type ballotRepository struct {
	Repository
	tx *ballotTransaction
}

func (r ballotRepository) WithPoll(_ context.Context, _ string, f func(LockedPoll) error) error {
	return f(r.tx)
}

type ballotTransaction struct {
	LockedPoll
	poll  domain.Poll
	saved []string
}

func (tx *ballotTransaction) Poll() domain.Poll { return tx.poll }
func (tx *ballotTransaction) Now() time.Time    { return time.Now() }
func (tx *ballotTransaction) SaveVote(_ context.Context, _ string, ids []string, name *string) (domain.Vote, error) {
	tx.saved = ids
	return domain.Vote{OptionIDs: ids, Name: name}, nil
}
func TestMultipleChoiceValidation(t *testing.T) {
	for _, tt := range []struct {
		name     string
		multiple bool
		input    VoteInput
		valid    bool
		want     []string
	}{
		{"legacy", false, VoteInput{OptionID: "a"}, true, []string{"a"}},
		{"single_array", false, VoteInput{OptionIDs: []string{"a"}}, true, []string{"a"}},
		{"multiple_disabled", false, VoteInput{OptionIDs: []string{"a", "b"}}, false, nil},
		{"ordered_multiple", true, VoteInput{OptionIDs: []string{"b", "a"}}, true, []string{"a", "b"}},
		{"empty", true, VoteInput{}, false, nil},
		{"empty_array", true, VoteInput{OptionIDs: []string{}}, false, nil},
		{"mixed_fields", true, VoteInput{OptionID: "a", OptionIDs: []string{"a"}}, false, nil},
		{"duplicates", true, VoteInput{OptionIDs: []string{"a", "a"}}, false, nil},
		{"foreign", true, VoteInput{OptionIDs: []string{"a", "foreign"}}, false, nil},
		{"too_many", true, VoteInput{OptionIDs: []string{"a", "b", "c"}}, false, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tx := &ballotTransaction{poll: domain.Poll{Anonymous: true, AllowMultipleChoices: tt.multiple, Options: []domain.Option{{ID: "a"}, {ID: "b"}}}}
			_, err := New(ballotRepository{tx: tx}).Vote(t.Context(), "poll", "browser", tt.input)
			if tt.valid {
				if err != nil || !reflect.DeepEqual(tx.saved, tt.want) {
					t.Fatalf("saved %v err %v", tx.saved, err)
				}
			} else if !errors.Is(err, domain.ErrInvalid) || tx.saved != nil {
				t.Fatalf("saved invalid vote: %v %v", tx.saved, err)
			}
		})
	}
}
