package calendar

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/semastep96/events_calendar/events"
	"github.com/semastep96/events_calendar/storage"
)

type Calendar struct {
	events       map[string]*events.Event
	storage      storage.Store
	Notification chan string
}

func New(s storage.Store) *Calendar {
	return &Calendar{events: make(map[string]*events.Event), storage: s, Notification: make(chan string)}
}

func (c *Calendar) Save() error {
	data, err := json.Marshal(c.events)
	if err != nil {
		return err
	}
	saveErr := c.storage.Save(data)
	return saveErr
}

func (c *Calendar) Load() error {
	data, err := c.storage.Load()
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	temp := make(map[string]*events.Event)
	unmarshalErr := json.Unmarshal(data, &temp)
	if unmarshalErr != nil {
		return unmarshalErr
	}
	validationErr := validateEvents(temp)
	if validationErr != nil {
		return validationErr
	}
	c.events = temp
	c.startRemindersAfterLoad()
	return nil
}

func (c *Calendar) startRemindersAfterLoad() {
	for _, event := range c.events {
		eventAndReminderExist := event != nil && event.Reminder != nil
		shouldStart := eventAndReminderExist && !event.Reminder.Sent

		if shouldStart {
			event.Reminder.SetNotifier(c.Notify)
			event.Reminder.Start()
		}
	}
}

func (c *Calendar) AddEvent(title string, date string, priority events.Priority) (*events.Event, error) {
	e, err := events.NewEvent(title, date, priority)
	if err != nil {
		return nil, err
	}
	c.events[e.Id] = e
	return e, nil
}

func (c *Calendar) DeleteEvent(id string) error {
	_, exists := c.events[id]
	if exists {
		delete(c.events, id)
		return nil
	}
	return errors.New("event with id \"" + id + "\" not found")
}

func (c *Calendar) EditEvent(id string, title string, startAt string, priority events.Priority) error {
	e, exists := c.events[id]
	if !exists {
		return errors.New("event with id \"" + id + "\" not found")
	}
	updateErr := e.Update(title, startAt, priority)
	if updateErr != nil {
		return updateErr
	}
	return nil
}

func (c Calendar) GetEvents() map[string]*events.Event {
	return c.events
}

func (c *Calendar) SetEventReminder(eventId string, message string, at string) error {
	event, exist := c.events[eventId]
	if !exist || event == nil {
		return errors.New(eventNotFoundMsg)
	}
	return event.AddReminder(message, at, c.Notify)
}

func (c *Calendar) RemoveEventReminder(eventId string) error {
	event, exist := c.events[eventId]
	if !exist || event == nil {
		return errors.New(eventNotFoundMsg)
	}
	event.RemoveReminder()
	return nil
}

func (c *Calendar) Notify(msg string) {
	c.Notification <- msg
}
