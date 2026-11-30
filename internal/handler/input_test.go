package handler

import (
	"encoding/json"
	"testing"
)

func TestStrictRFC3339(t *testing.T) {
	for _, text := range []string{"2027-01-01T15:00:00Z", "2027-01-01T15:00:00.123456789-03:00", "2027-01-01T15:00:00+02:30"} {
		var value jsonTime
		data, _ := json.Marshal(text)
		if err := json.Unmarshal(data, &value); err != nil {
			t.Errorf("valid %s: %v", text, err)
		}
	}
	for _, text := range []string{"2027-01-01T15:00:00", "2027-01-01T5:00:00Z", "2027-01-01T15:00:00,1Z", "2027-01-01T15:00:00+24:00", "2027-01-01T15:00:00+01:60", "2027-02-30T15:00:00Z"} {
		var value jsonTime
		data, _ := json.Marshal(text)
		if err := json.Unmarshal(data, &value); err == nil {
			t.Errorf("accepted invalid timestamp %s", text)
		}
	}
}
