package service_test

import (
	"context"
	"errors"
	"testing"

	"{{.ModulePath}}/internal/domain"
	"{{.ModulePath}}/internal/repository"
	"{{.ModulePath}}/internal/service"
)

func TestGreetingServiceGreet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prefix  string
		input   string
		want    string
		wantErr error
	}{
		{name: "greets a name", prefix: "Hello", input: "Ada", want: "Hello, Ada!"},
		{name: "trims surrounding whitespace", prefix: "Hello", input: "  Ada  ", want: "Hello, Ada!"},
		{name: "uses the configured prefix", prefix: "Hi", input: "Ada", want: "Hi, Ada!"},
		{name: "rejects an empty name", prefix: "Hello", input: "   ", wantErr: domain.ErrEmptyName},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := repository.NewMemoryGreetingRepository()
			svc := service.NewGreetingService(repo, tt.prefix)

			got, err := svc.Greet(context.Background(), tt.input)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Greet() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Greet() unexpected error: %v", err)
			}
			if got.Message != tt.want {
				t.Errorf("Greet().Message = %q, want %q", got.Message, tt.want)
			}
			if got.CreatedAt.IsZero() {
				t.Error("Greet().CreatedAt is zero, want a timestamp")
			}
			stored, err := repo.List(context.Background())
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if len(stored) != 1 {
				t.Errorf("stored greetings = %d, want 1", len(stored))
			}
		})
	}
}

func TestGreetingServiceList(t *testing.T) {
	t.Parallel()

	repo := repository.NewMemoryGreetingRepository()
	svc := service.NewGreetingService(repo, "Hello")

	if _, err := svc.Greet(context.Background(), "Ada"); err != nil {
		t.Fatalf("Greet() unexpected error: %v", err)
	}

	got, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("List() returned %d greetings, want 1", len(got))
	}
	if got[0].Message != "Hello, Ada!" {
		t.Errorf("List()[0].Message = %q, want %q", got[0].Message, "Hello, Ada!")
	}
}
