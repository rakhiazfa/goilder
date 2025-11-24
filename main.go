package main

import (
	"context"

	"github.com/rakhiazfa/goilder/manager"
	"github.com/sirupsen/logrus"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wm := manager.NewWorkerManager()

	w := wm.CreateWorker()

	if err := w.Start(ctx); err != nil {
		logrus.WithError(err).Fatal("failed to start worker")
	}
	defer func() {
		if err := w.Stop(ctx); err != nil {
			logrus.WithError(err).Fatal("failed to stop worker")
		}
	}()

	w.Exec(ctx, `apt-get update`)
	w.Exec(ctx, `apt-get install git -y`)
	w.Exec(ctx, `git clone https://github.com/rakhiazfa/fiber-boilerplate`)
	w.Exec(ctx, `cd fiber-boilerplate && ls -al`)
}
