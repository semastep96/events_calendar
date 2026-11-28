package tests_test

import (
	"strings"
	"testing"

	"github.com/semastep96/events_calendar/validations"
)

func TestMessageValidation(t *testing.T) {
	empty := ""
	short := "kate"
	large := strings.Repeat("a", 101)
	nice := strings.Repeat("x", 86) + "message@#$!/\\."

	if validations.ValidateMessage(empty) {
		t.Errorf("Empty message should be invalid")
	}
	if validations.ValidateMessage(short) {
		t.Errorf("Short messages under 4 letters should is invalid")
	}
	if validations.ValidateMessage(large) {
		t.Errorf("Large messages bigger than 100 letters should be invalid - msg -> %s", large)
	}
	if !validations.ValidateMessage(nice) {
		t.Errorf("Msg -> %s -> should be valid", nice)
	}
}
