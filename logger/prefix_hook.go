package logger

import (
	"github.com/sirupsen/logrus"
)

type PrefixHook struct {
	Prefix string
}

func (h *PrefixHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *PrefixHook) Fire(e *logrus.Entry) error {
	e.Message = h.Prefix + " " + e.Message
	return nil
}
