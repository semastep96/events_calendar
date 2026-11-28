package cmd

import (
	"errors"
	"time"

	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
	"github.com/semastep96/events_calendar/calendar"
)

type Cmd struct {
	calendar *calendar.Calendar
	log      log
}

const emptyCmdMsg = `Для помощи введите - help`

func New(calendar *calendar.Calendar) *Cmd {
	return &Cmd{calendar: calendar, log: log{}}
}

func (c *Cmd) executor(input string) {
	c.log.add(logRecord{LogType: logInput, Str: input, Date: time.Now()})
	parts, err := shlex.Split(input)
	if err != nil {
		c.handleErr(err)
		return
	}
	if len(parts) == 0 {
		c.handleErr(errors.New(emptyCmdMsg))
		return
	}

	cmd := Command(parts[0])

	switch cmd {
	case CommandAdd:
		c.handleAddCmd(parts)
	case CommandList:
		c.printEvents()
	case CommandRemove:
		c.handleRemoveCmd(parts)
	case CommandUpdate:
		c.handleUpdateCmd(parts)
	case CommandReminder:
		c.handleReminderCmd(parts)
	case CommandLog:
		c.handleLogCmd(parts)
	case CommandExit:
		c.handleExitCmd()
	case CommandHelp:
		c.handleHelpCmd()
	default:
		c.output("Команда не распознана. Введите " + string(CommandHelp) + " для справки")
		return
	}
}

func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {
	suggestions := []prompt.Suggest{
		{Text: string(CommandAdd), Description: CommandAdd.GetDescription()},
		{Text: string(CommandList), Description: CommandList.GetDescription()},
		{Text: string(CommandUpdate), Description: CommandUpdate.GetDescription()},
		{Text: string(CommandRemove), Description: CommandRemove.GetDescription()},
		{Text: string(CommandReminder), Description: CommandReminder.GetDescription()},
		{Text: string(CommandLog), Description: CommandLog.GetDescription()},
		{Text: string(CommandHelp), Description: CommandHelp.GetDescription()},
		{Text: string(CommandExit), Description: CommandExit.GetDescription()},
	}
	return prompt.FilterHasPrefix(suggestions, d.GetWordBeforeCursor(), true)
}

func (c *Cmd) Run() {
	go func() {
		for msg := range c.calendar.Notification {
			c.output("\nНапоминание - " + msg)
		}
	}()
	p := prompt.New(c.executor, c.completer, prompt.OptionPrefix("> "))
	p.Run()
}
