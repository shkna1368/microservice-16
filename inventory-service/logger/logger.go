package logger

import (
	"log"
	"os"
)

type Logger struct {
	file   *os.File
	logger *log.Logger
}

func New() *Logger {
	os.MkdirAll("/app/logs", 0755)
	f, err := os.OpenFile("/app/logs/inventory-service.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		f = os.Stdout
	}
	return &Logger{file: f, logger: log.New(f, "[inventory] ", log.LstdFlags)}
}

func (l *Logger) Log(msg string) {
	l.logger.Println(msg)
}

func (l *Logger) Close() {
	if l.file != nil {
		l.file.Close()
	}
}
