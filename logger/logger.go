package logger

import (
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
)

type loggerT string

var mu sync.Mutex

const (
	inputT  loggerT = "Input"
	outputT loggerT = "Output"
	errorT  loggerT = "Error"
	systemT loggerT = "System"
)

var (
	file      *os.File
	appLogger *log.Logger
)

const FileName string = "app.log"

func InitLogger() {
	var logFile, err = os.OpenFile(FileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("Ошибка при открытии файла логгера: %v", err)
	}
	file = logFile
	flags := log.Lshortfile | log.Ldate | log.Ltime | log.Lmicroseconds
	appLogger = log.New(file, "", flags)
}

func output(msg string, loggerType loggerT) error {
	if appLogger == nil {
		return errors.New("logger not initialized")
	}
	mu.Lock()
	appLogger.SetPrefix(string(loggerType) + ": ")
	err := appLogger.Output(2, msg)
	if err != nil {
		mu.Unlock()
		return fmt.Errorf("ошибка при записи лога в файл -> %w", err)
	}
	mu.Unlock()
	return nil
}

func Input(msg string) error {
	return output(msg, inputT)
}

func Output(msg string) error {
	return output(msg, outputT)
}

func Error(msg string) error {
	return output(msg, errorT)
}

func System(msg string) error {
	return output(msg, systemT)
}

func Close() error {
	System(fmt.Sprintf("Файл лога %s закрывается", FileName))
	return file.Close()
}
