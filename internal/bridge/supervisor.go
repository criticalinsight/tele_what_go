package bridge

import (
	"context"
	"fmt"
	"sync"
)

// Service defines the lifecycle of a component that can be started and stopped.
type Service interface {
	Start(ctx context.Context) error
	Stop()
}

// Supervisor manages the ordered lifecycle of multiple independent services.
// It ensures that components are started in the correct dependency order
// and shut down gracefully in reverse order.
type Supervisor struct {
	services []struct {
		name string
		svc  Service
	}
	ctx    context.Context
	cancel context.CancelFunc
	mu     sync.Mutex
	running bool
}

func NewSupervisor() *Supervisor {
	return &Supervisor{}
}

func (s *Supervisor) Add(name string, svc Service) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.services = append(s.services, struct {
		name string
		svc  Service
	}{name, svc})
}

func (s *Supervisor) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	s.ctx, s.cancel = context.WithCancel(ctx)
	s.running = true
	s.mu.Unlock()

	for _, entry := range s.services {
		fmt.Printf("[Supervisor] Starting %s...\n", entry.name)
		if err := entry.svc.Start(s.ctx); err != nil {
			return fmt.Errorf("failed to start %s: %w", entry.name, err)
		}
	}
	return nil
}

func (s *Supervisor) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	s.running = false
	if s.cancel != nil {
		s.cancel()
	}

	// Stop in reverse order
	for i := len(s.services) - 1; i >= 0; i-- {
		entry := s.services[i]
		fmt.Printf("[Supervisor] Stopping %s...\n", entry.name)
		entry.svc.Stop()
	}
}
