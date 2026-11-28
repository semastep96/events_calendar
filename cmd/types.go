package cmd

type Command string

const (
	CommandAdd      Command = "add"
	CommandList     Command = "list"
	CommandUpdate   Command = "update"
	CommandRemove   Command = "remove"
	CommandReminder Command = "reminder"
	CommandLog      Command = "log"
	CommandHelp     Command = "help"
	CommandExit     Command = "exit"
)

func (c Command) GetAllCommands() []Command {
	return []Command{CommandAdd, CommandList, CommandUpdate, CommandRemove, CommandReminder, CommandLog, CommandHelp, CommandExit}
}

func (c Command) GetFormat() string {
	format := "Формат: "
	switch c {
	case CommandAdd:
		format += `add "название события" "дата и время" "приоритет"`
	case CommandList:
		format += `list`
	case CommandUpdate:
		format += `update "id" "название события" "дата и время" "приоритет"`
	case CommandRemove:
		format += `remove "id"`
	case CommandReminder:
		format += `
	reminder add "eventId" "сообщение" "дата и время"
	reminder rm "eventId"`
	case CommandLog:
		format += `
	log print
	log save "filename"
	log from "filename"`
	case CommandHelp:
		format += `help`
	case CommandExit:
		format += `exit`
	default:
		format = ""
	}
	return format
}

func (c Command) GetDescription() string {
	description := ""
	switch c {
	case CommandAdd:
		description = "добавляет событие"
	case CommandList:
		description = "выводит все события"
	case CommandUpdate:
		description = "обновляет событие"
	case CommandRemove:
		description = "удаляет событие"
	case CommandReminder:
		description = "управление напоминаниями"
	case CommandLog:
		description = "вывести лог, сохранить или загрузить(с заменой текущего)"
	case CommandHelp:
		description = "показывает справку"
	case CommandExit:
		description = "сохранить и выйти"
	default:
		description = "неопознанная команда"
	}
	return description
}
