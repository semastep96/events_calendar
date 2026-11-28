package calendar

import (
	"errors"

	"github.com/semastep96/events_calendar/events"
)

const eventNotFoundMsg string = "event not found"

const ValidateEventsErrMsg string = "events is invalid"

func validateEvents(e map[string]*events.Event) error {
	validationErr := errors.New(ValidateEventsErrMsg)
	if e == nil {
		return validationErr
	}
	for id, ev := range e {
		err := ev.Validate()
		if err != nil {
			return validationErr
		}
		if id != ev.Id {
			return validationErr
		}
	}
	return nil
}
