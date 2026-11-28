package tests_test

import (
	"testing"
	"time"

	"github.com/semastep96/events_calendar/reminder"
)

func TestReminderCallNotifier(t *testing.T) {
	testWord := "testWord"
	ch := make(chan string)

	_, err := reminder.NewReminder(testWord, time.Now(), func(msg string) { ch <- msg })

	if err != nil {
		t.Errorf("Get err when create reminder!")
		return
	}

	result := <-ch

	if result != testWord {
		t.Errorf("notifier should be called with %s but called with %s", testWord, result)
	}
}
