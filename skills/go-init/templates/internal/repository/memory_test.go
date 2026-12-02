package repository_test

import (
	"context"
	"errors"
	"testing"

	"{{.ModulePath}}/internal/domain"
	"{{.ModulePath}}/internal/repository"
)

func TestMemoryGreetingRepositorySave(t *testing.T) {
	t.Parallel()

	repo := repository.NewMemoryGreetingRepository()
	if err := repo.Save(context.Background(), domain.Greeting{Message: "hello"}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if got := repo.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
}

func TestMemoryGreetingRepositorySaveCanceled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	repo := repository.NewMemoryGreetingRepository()
	err := repo.Save(ctx, domain.Greeting{Message: "hello"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Save() error = %v, want %v", err, context.Canceled)
	}
	if got := repo.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}
}
