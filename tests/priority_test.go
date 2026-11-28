package tests_test

import (
	"testing"

	"github.com/semastep96/events_calendar/events"
)

func TestPriorityValidation(t *testing.T) {
	validPriors := []events.Priority{events.PriorityHigh, events.PriorityLow, events.PriorityMedium}
	invalidPriors := []events.Priority{"", "some val", "loWWW", "extra"}

	for _, p := range validPriors {
		err := p.Validate()
		if err != nil {
			t.Errorf("Priority %s is valid but validation return err %v", p, err)
		}
	}

	for _, p := range invalidPriors {
		err := p.Validate()
		if err == nil {
			t.Errorf("Priority %s is invalid but validation not return err", p)
		}
	}
}
