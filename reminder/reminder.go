package reminder

import (
	"errors"
	"sync"
	"time"

	"github.com/semastep96/events_calendar/validations"
)

type Notifier func(msg string)
type Reminder struct {
	Message       string    `json:"message"`
	At            time.Time `json:"at"`
	Sent          bool      `json:"sent"`
	notifier      Notifier
	timer         *time.Timer
	reminderMutex sync.Mutex
}

var MessageValidationError error = errors.New("Message is invalid")


func NewReminder(message string, at time.Time, notifier Notifier) (*Reminder, error) {
	if !validations.ValidateMessage(message) {
		return nil, MessageValidationError
	}
	r := &Reminder{
		Message:  message,
		At:       at,
		Sent:     false,
		timer:    nil,
		notifier: notifier,
	}
	r.Start()
	return r, nil
}

func (r *Reminder) Start() {
	r.reminderMutex.Lock()
	if r.Sent {
		r.reminderMutex.Unlock()
		return
	}
	dur := time.Until(r.At)

	wantStop := r.timer != nil
	r.reminderMutex.Unlock()

	if wantStop {
		r.Stop()
	}

	r.reminderMutex.Lock()
	r.timer = time.AfterFunc(dur, r.Send)
	r.reminderMutex.Unlock()
}

func (r *Reminder) SetNotifier(notifier Notifier) {
	r.reminderMutex.Lock()
	defer r.reminderMutex.Unlock()
	r.notifier = notifier
}

func (r *Reminder) Send() {
	r.reminderMutex.Lock()
	if r.Sent {
		r.reminderMutex.Unlock()
		return
	}
	if r.notifier != nil {
		r.notifier(r.Message)
	}
	r.Sent = true
	r.reminderMutex.Unlock()
	r.Stop()
}

func (r *Reminder) Stop() {
	r.reminderMutex.Lock()
	defer r.reminderMutex.Unlock()
	if r.timer == nil {
		return
	}
	r.timer.Stop()
	r.timer = nil
}
