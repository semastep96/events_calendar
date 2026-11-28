package cmd

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/semastep96/events_calendar/logger"
	"github.com/semastep96/events_calendar/storage"
)

type logCommand string

const (
	logPrint logCommand = "print"
	logSave  logCommand = "save"
	logFrom  logCommand = "from"
)

type logRecordType string

var logMu sync.Mutex

const (
	logInput  logRecordType = "input"
	logOutput logRecordType = "output"
	logErr    logRecordType = "error"
)

type logRecord struct {
	LogType logRecordType `json:"log_type"`
	Str     string        `json:"str"`
	Date    time.Time     `json:"date"`
}

type log []logRecord

const saveSuccessMsg = "Успешно сохранено"
const loadSuccessMsg = "Успешно загружено"

func (l *log) printAll() {
	fmt.Println("Полный лог ввода вывода")
	logMu.Lock()
	for _, record := range *l {
		fmt.Println(record.Date.Format(outputDateFormat), "|", record.LogType, ">>>", record.Str)
	}
	logMu.Unlock()
	l.add(logRecord{LogType: logOutput, Str: "Полный вывод лога", Date: time.Now()})
}

func (l *log) add(record logRecord) {
	switch record.LogType {
	case logInput:
		err := logger.Input(record.Str)
		if err != nil {
			fmt.Println(err)
		}
	case logOutput:
		err := logger.Output(record.Str)
		if err != nil {
			fmt.Println(err)
		}
	case logErr:
		err := logger.Error(record.Str)
		if err != nil {
			fmt.Println(err)
		}
	}
	logMu.Lock()
	defer logMu.Unlock()
	*l = append(*l, record)
}

func (l *log) save(filename string) {
	zip := storage.NewZip(filename)
	logMu.Lock()
	bytesLog, err := json.Marshal(l)
	logMu.Unlock()
	if err != nil {
		fmt.Println(err)
		l.add(logRecord{LogType: logErr, Str: err.Error(), Date: time.Now()})
		return
	}
	err = zip.Save(bytesLog)
	if err != nil {
		fmt.Println(err)
		l.add(logRecord{LogType: logErr, Str: err.Error(), Date: time.Now()})
		return
	}

	fmt.Println(saveSuccessMsg)
	l.add(logRecord{LogType: logOutput, Str: saveSuccessMsg, Date: time.Now()})
}

func (l *log) load(filename string) {
	zip := storage.NewZip(filename)
	bytesLog, err := zip.Load()
	if err != nil {
		fmt.Println(err)
		l.add(logRecord{LogType: logErr, Str: err.Error(), Date: time.Now()})
		return
	}
	var newLog log = log{}
	err = json.Unmarshal(bytesLog, &newLog)
	if err != nil {
		fmt.Println(err)
		l.add(logRecord{LogType: logErr, Str: err.Error(), Date: time.Now()})
		return
	}

	logMu.Lock()
	*l = newLog
	logMu.Unlock()

	fmt.Println(loadSuccessMsg)
	l.add(logRecord{LogType: logOutput, Str: loadSuccessMsg, Date: time.Now()})
}
