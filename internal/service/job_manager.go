package service

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type JobManager struct {
	mu     sync.Mutex
	cancel map[uuid.UUID]context.CancelFunc
}

func NewJobManager() *JobManager {
	return &JobManager{cancel: make(map[uuid.UUID]context.CancelFunc)}
}

func (m *JobManager) Register(jobID uuid.UUID, cancel context.CancelFunc) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cancel[jobID] = cancel
}

func (m *JobManager) Unregister(jobID uuid.UUID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.cancel, jobID)
}

func (m *JobManager) Cancel(jobID uuid.UUID) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	fn, ok := m.cancel[jobID]
	if !ok {
		return false
	}
	fn()
	delete(m.cancel, jobID)
	return true
}
