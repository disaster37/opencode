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

	got, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("List() returned %d greetings, want 1", len(got))
	}
	if got[0].Message != "hello" {
		t.Errorf("List()[0].Message = %q, want %q", got[0].Message, "hello")
	}
}

func TestMemoryGreetingRepositoryContextCanceled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	repo := repository.NewMemoryGreetingRepository()
	if err := repo.Save(ctx, domain.Greeting{Message: "hello"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Save() error = %v, want %v", err, context.Canceled)
	}
	if _, err := repo.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("List() error = %v, want %v", err, context.Canceled)
	}
}
