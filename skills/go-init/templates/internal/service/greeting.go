// Package service implements the application's use cases. It orchestrates
// domain entities and repositories and knows nothing about CLI, HTTP, or SQL.
package service

import (
	"context"
	"fmt"
	"strings"

	"{{.ModulePath}}/internal/domain"
)

// GreetingService implements the "greet" use case.
type GreetingService struct {
	repo   domain.GreetingRepository
	prefix string
}

// NewGreetingService wires the service to its repository.
func NewGreetingService(repo domain.GreetingRepository, prefix string) *GreetingService {
	return &GreetingService{repo: repo, prefix: prefix}
}

// Greet validates the name, builds the greeting, and stores it.
func (s *GreetingService) Greet(ctx context.Context, name string) (domain.Greeting, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Greeting{}, domain.ErrEmptyName
	}

	greeting := domain.Greeting{Message: fmt.Sprintf("%s, %s!", s.prefix, name)}
	if err := s.repo.Save(ctx, greeting); err != nil {
		return domain.Greeting{}, fmt.Errorf("save greeting: %w", err)
	}
	return greeting, nil
}
