package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/semastep96/events_calendar/events"
	"github.com/semastep96/events_calendar/logger"
	"github.com/semastep96/events_calendar/reminder"
)

type ReminderCommand string

const (
	ReminderCommandAdd ReminderCommand = "add"
	ReminderCommandRm  ReminderCommand = "rm"
)

func (c *Cmd) handleHelpCmd() {
	for _, command := range CommandHelp.GetAllCommands() {
		c.output(string(command) + " - " + command.GetDescription() + " | " + command.GetFormat())
	}
}

func (c *Cmd) handleExitCmd() {
	err := c.calendar.Save()
	if err != nil {
		c.handleErr(err)
		return
	}

	err = logger.System("Программа корректно завершает работу")
	if err != nil {
		c.handleErr(err)
	}
	err = logger.Close()
	if err != nil {
		c.handleErr(err)
	}

	close(c.calendar.Notification)
	os.Exit(0)
}

func (c *Cmd) handleLogCmd(parts []string) {
	if len(parts) < 2 {
		c.output(CommandLog.GetFormat())
		return
	}
	command := logCommand(parts[1])
	switch command {
	case logPrint:
		c.log.printAll()
	case logSave:
		if len(parts) != 3 {
			c.output(CommandLog.GetFormat())
			return
		}
		filename := parts[2]
		c.log.save(filename)
	case logFrom:
		if len(parts) != 3 {
			c.output(CommandLog.GetFormat())
			return
		}
		filename := parts[2]
		c.log.load(filename)
	default:
		c.output(CommandLog.GetFormat())
	}
}

func (c *Cmd) handleReminderCmd(parts []string) {
	if len(parts) < 2 {
		c.output(CommandReminder.GetFormat())
		return
	}
	command := ReminderCommand(parts[1])
	switch command {
	case ReminderCommandAdd:
		if len(parts) != 5 {
			c.output(CommandReminder.GetFormat())
			return
		}
		eventId := parts[2]
		msg := parts[3]
		date := parts[4]
		err := c.calendar.SetEventReminder(eventId, msg, date)
		if errors.Is(err, reminder.MessageValidationError) {
			c.handleErr(errors.New("Размер сообщения должен быть в пределах от 5 до 100 символов"))
			return
		}
		if err != nil {
			c.handleErr(err)
			return
		}
		c.output("Добавлено напоминание для события с id: " + eventId)
		return
	case ReminderCommandRm:
		if len(parts) != 3 {
			c.output(CommandReminder.GetFormat())
			return
		}
		eventId := parts[2]
		err := c.calendar.RemoveEventReminder(eventId)
		if err != nil {
			c.handleErr(err)
			return
		}
		c.output("Удалено напоминание для события с id: " + eventId)
		return
	}
	c.output(CommandReminder.GetFormat())
}

func (c *Cmd) handleUpdateCmd(parts []string) {
	if len(parts) != 5 {
		c.output(CommandUpdate.GetFormat())
		return
	}
	id := parts[1]
	title := parts[2]
	date := parts[3]
	priority := events.Priority(parts[4])
	err := c.calendar.EditEvent(id, title, date, priority)
	if err != nil {
		c.handleErr(err)
		return
	}
	c.output("Обновлено событие с id: " + id)
}

func (c *Cmd) handleRemoveCmd(parts []string) {
	if len(parts) != 2 {
		c.output(CommandRemove.GetFormat())
		return
	}
	id := parts[1]
	err := c.calendar.DeleteEvent(id)
	if err != nil {
		c.handleErr(err)
		return
	}
	c.output("Удалено событие с id: " + id)
}

func (c *Cmd) handleAddCmd(parts []string) {
	if len(parts) != 4 {
		c.output(CommandAdd.GetFormat())
		return
	}
	title := parts[1]
	date := parts[2]
	priority := events.Priority(parts[3])
	e, err := c.calendar.AddEvent(title, date, priority)
	if err != nil {
		c.handleErr(err)
		return
	}
	c.printEvent(*e, "Добавлено успешно: ")
}

func (c *Cmd) printEvent(e events.Event, prefix string) {
	msg := fmt.Sprintf("%s%s - %s - %s - id: %s", prefix, e.Title, e.Priority, e.StartAt.Format(outputDateFormat), e.Id)
	c.output(msg)
}

func (c *Cmd) printEvents() {
	for _, e := range c.calendar.GetEvents() {
		if e != nil {
			c.printEvent(*e, "")
		}
	}
}
