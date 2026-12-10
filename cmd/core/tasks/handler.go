package tasks

import (
	"context"
	"errors"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/internal/database/models"
)

type TaskHandler struct {
	Process func(context.Context, core.Client, *models.Task) error
}

// ErrContinue tells the queue that the handler saved its progress in the task and should run again at task.ScheduledAfter, without using up a try.
var ErrContinue = errors.New("task continues later")

var defaultHandlers = make(map[models.TaskType]TaskHandler)

func DefaultHandlers() map[models.TaskType]TaskHandler {
	return defaultHandlers
}
