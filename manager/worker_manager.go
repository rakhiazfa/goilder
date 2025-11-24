package manager

import (
	"sync"

	"github.com/rakhiazfa/goilder/worker"
	"github.com/sirupsen/logrus"
)

type WorkerManager struct {
	log     *logrus.Logger
	mu      sync.Mutex
	workers []*worker.Worker
}

func NewWorkerManager() *WorkerManager {
	return &WorkerManager{
		log: logrus.New(),
	}
}

func (wm *WorkerManager) CreateWorker(options ...worker.WorkerOptions) *worker.Worker {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	workerId := len(wm.workers) + 1
	w := worker.New(uint64(workerId), options...)

	wm.workers = append(wm.workers, w)

	return w
}
