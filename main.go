package main

import (
	"fmt"

	"github.com/semastep96/events_calendar/calendar"
	"github.com/semastep96/events_calendar/cmd"
	"github.com/semastep96/events_calendar/logger"
	"github.com/semastep96/events_calendar/storage"
)

func main() {
	logger.InitLogger()
	defer logger.Close()
	s := storage.NewJson("calendar.json")
	c := calendar.New(s)
	defer close(c.Notification)

	err := c.Load()
	if err != nil {
		errMsg := fmt.Sprintf("Ошибка при загрузке: %s", err)
		loggerErr := logger.Error(errMsg)
		if loggerErr != nil {
			fmt.Println(loggerErr)
		}
		fmt.Println(errMsg)
		return
	}

	err = logger.System("Программа запущена успешно, данные загружены")
	if err != nil {
		fmt.Println(err)
		return
	}

	cli := cmd.New(c)
	cli.Run()
}
