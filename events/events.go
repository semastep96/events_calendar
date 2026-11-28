package events

import (
	"errors"
	"fmt"
	"time"

	"github.com/araddon/dateparse"
	"github.com/semastep96/events_calendar/reminder"
	"github.com/semastep96/events_calendar/validations"
)

type Event struct {
	Id       string             `json:"id"`
	Title    string             `json:"title"`
	StartAt  time.Time          `json:"start_at"`
	Priority Priority           `json:"priority"`
	Reminder *reminder.Reminder `json:"reminder"`
}

func NewEvent(title string, date string, priority Priority) (*Event, error) {
	if !validations.ValidateTitle(title) {
		return nil, errors.New(titleValidationErrMsg)
	}

	t, err := dateparse.ParseLocal(date)
	if err != nil {
		return nil, errors.New(dateErrMsg)
	}

	priorErr := priority.Validate()
	if priorErr != nil {
		return nil, priorErr
	}

	return &Event{
		Id:       getNewId(),
		Title:    title,
		StartAt:  t,
		Priority: priority,
		Reminder: nil,
	}, nil
}

func (e *Event) AddReminder(message string, at string, notifier reminder.Notifier) error {
	t, err := dateparse.ParseLocal(at)
	if err != nil {
		return errors.New(dateErrMsg)
	}
	newReminder, err := reminder.NewReminder(message, t, notifier)
	if err != nil {
		return fmt.Errorf("Can't create reminder. Error -> %w", err)
	}
	e.RemoveReminder()
	e.Reminder = newReminder
	return nil
}

func (e *Event) RemoveReminder() {
	if e.Reminder != nil {
		e.Reminder.Stop()
	}
	e.Reminder = nil
}

func (e *Event) Update(title string, date string, priority Priority) error {
	if !validations.ValidateTitle(title) {
		return errors.New(titleValidationErrMsg)
	}

	t, err := dateparse.ParseLocal(date)
	if err != nil {
		return errors.New(dateErrMsg)
	}

	priorErr := priority.Validate()
	if priorErr != nil {
		return priorErr
	}

	e.StartAt = t
	e.Title = title
	e.Priority = priority
	return nil
}

func (e *Event) Validate() error {
	err := errors.New(eventValidationErrMsg)
	if e == nil {
		return err
	}
	emptyId := e.Id == ""

	withInvalidField := emptyId || !validations.ValidateTitle(e.Title) || e.StartAt.IsZero() || e.Priority.Validate() != nil

	if withInvalidField {
		return err
	}
	return nil
}
