package xlog

import (
	"github.com/sirupsen/logrus"
)

// CallerHook is a hook designed for dealing with logs in test scenarios.
type CallerHook struct {
}

// NewCallerHook installs a test hook for a given local logger.
func NewCallerHook(logger *logrus.Logger) *CallerHook {
	hook := new(CallerHook)
	logger.Hooks.Add(hook)
	return hook
}

func (t *CallerHook) Fire(e *logrus.Entry) error {
	if e.HasCaller() {
		e.Caller = getCaller()
	}
	return nil
}

func (t *CallerHook) Levels() []logrus.Level {
	return logrus.AllLevels
}
