package service

import (
	"ffresources/internal/platform/uilog"
	logging "ffresources/internal/shared/logging"
)

type LogService struct{}

func (LogService) History() []uilog.Entry {
	return uilog.History()
}

func (LogService) ClearLog() error {
	uilog.Clear()
	return nil
}

func (LogService) WriteLog(level, message string, fields map[string]any) error {
	return logging.FromFrontend(level, message, fields)
}
