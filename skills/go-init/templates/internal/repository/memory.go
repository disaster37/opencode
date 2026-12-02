// Package repository implements the storage interfaces defined by the domain.
package repository

import (
	"context"
	"sync"

	"{{.ModulePath}}/internal/domain"
)

// MemoryGreetingRepository keeps greetings in memory. It is the default
// implementation for the scaffold; replace it with a database-backed one.
type MemoryGreetingRepository struct {
	mu        sync.RWMutex
	greetings []domain.Greeting
}

var _ domain.GreetingRepository = (*MemoryGreetingRepository)(nil)

// NewMemoryGreetingRepository returns an empty in-memory repository.
func NewMemoryGreetingRepository() *MemoryGreetingRepository {
	return &MemoryGreetingRepository{}
}

// Save implements domain.GreetingRepository.
func (r *MemoryGreetingRepository) Save(ctx context.Context, greeting domain.Greeting) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.greetings = append(r.greetings, greeting)
	return nil
}

// List implements domain.GreetingRepository. It returns a copy so callers
// cannot mutate the repository's internal state.
func (r *MemoryGreetingRepository) List(ctx context.Context) ([]domain.Greeting, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]domain.Greeting(nil), r.greetings...), nil
}
