package logger

import (
	"log"
)

type Logger struct {
	env string
}

func New(env string) *Logger {
	return &Logger{env: env}
}

func (l *Logger) Info(msg string, kv ...interface{}) {
	log.Println("[INFO]", msg, kv)
}

func (l *Logger) Fatal(msg string, kv ...interface{}) {
	log.Println("[FATAL]", msg, kv)
}

func (l *Logger) Error(msg string, kv ...interface{}) {
	log.Println("[ERROR]", msg, kv)
}