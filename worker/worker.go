package worker

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/rakhiazfa/goilder/logger"
	"github.com/rakhiazfa/goilder/pkg/pointer"
	"github.com/sirupsen/logrus"
)

type WorkerOptions struct {
	Image      string
	Cmd        []string
	AutoRemove bool
}

type Worker struct {
	ID          uint64
	options     WorkerOptions
	log         *logrus.Logger
	cli         *client.Client
	containerID string
}

func New(id uint64, options ...WorkerOptions) *Worker {
	log := logrus.New()
	log.AddHook(&logger.PrefixHook{Prefix: fmt.Sprintf("[worker-%d]", id)})

	w := &Worker{
		ID: id,
		options: WorkerOptions{
			Image:      "ubuntu:latest",
			Cmd:        []string{"sleep", "infinity"},
			AutoRemove: true,
		},
		log: log,
	}

	if len(options) > 0 {
		w.options = options[0]
	}

	return w
}

func (w *Worker) Start(ctx context.Context) error {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return w.errorf("failed to initialize docker client: %w", err)
	}
	w.cli = cli

	w.log.WithField("image", w.options.Image).Info("pulling image . . .")

	out, err := cli.ImagePull(ctx, w.options.Image, image.PullOptions{})
	if err != nil {
		return w.errorf("failed to pull image: %w", err)
	}
	defer out.Close()

	io.Copy(os.Stdout, out)

	w.log.Infof("creating container from %s image . . .", w.options.Image)

	response, err := cli.ContainerCreate(
		ctx,
		&container.Config{
			Image: w.options.Image,
			Cmd:   w.options.Cmd,
			Tty:   false,
		},
		&container.HostConfig{
			AutoRemove: w.options.AutoRemove,
		},
		&network.NetworkingConfig{},
		nil,
		fmt.Sprintf("goilder_worker-%d", w.ID),
	)
	if err != nil {
		return w.errorf("failed to create container: %w", err)
	}
	w.containerID = response.ID

	w.log.Info("starting container . . .")

	err = cli.ContainerStart(ctx, w.containerID, container.StartOptions{})
	if err != nil {
		return w.errorf("failed to start container: %w", err)
	}

	w.log.Info("container started succesfully")

	return nil
}

func (w *Worker) Exec(ctx context.Context, cmd string) error {
	if w.containerID == "" {
		return w.errorf("worker container not started")
	}

	exec, err := w.cli.ContainerExecCreate(ctx, w.containerID, container.ExecOptions{
		Cmd:          []string{"/bin/sh", "-c", cmd},
		AttachStdout: true,
		AttachStderr: true,
		Tty:          false,
	})
	if err != nil {
		return w.errorf("failed to create exec: %w", err)
	}

	attach, err := w.cli.ContainerExecAttach(ctx, exec.ID, container.ExecAttachOptions{
		Tty: false,
	})
	if err != nil {
		return w.errorf("failed to attach exec: %w", err)
	}
	defer attach.Close()

	w.log.Infof("\033[93m$ %s\033[0m", cmd)

	scanner := bufio.NewScanner(attach.Reader)
	for scanner.Scan() {
		w.log.Info(scanner.Text())
	}

	return scanner.Err()
}

func (w *Worker) Stop(ctx context.Context) error {
	if w.containerID == "" {
		return w.errorf("worker container not started")
	}

	if err := w.cli.ContainerStop(ctx, w.containerID, container.StopOptions{
		Timeout: pointer.ToPtr(5),
	}); err != nil {
		return w.errorf("failed to stop the container: %w", err)
	}

	w.log.Info("container was stopped successfully")

	if w.options.AutoRemove {
		return nil
	}

	if err := w.cli.ContainerRemove(ctx, w.containerID, container.RemoveOptions{
		Force: true,
	}); err != nil {
		return w.errorf("failed to stop the container: %w", err)
	}

	w.log.Info("container was successfully deleted")

	return nil
}

func (w *Worker) prefix() string {
	return fmt.Sprintf("[worker-%d]", w.ID)
}

func (w *Worker) errorf(format string, a ...any) error {
	return fmt.Errorf("%s "+format, append([]any{w.prefix()}, a...)...)
}
