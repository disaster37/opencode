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
		input   string
		want    string
		wantErr error
	}{
		{name: "greets a name", input: "Ada", want: "Hello, Ada!"},
		{name: "trims surrounding whitespace", input: "  Ada  ", want: "Hello, Ada!"},
		{name: "rejects an empty name", input: "   ", wantErr: domain.ErrEmptyName},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := repository.NewMemoryGreetingRepository()
			svc := service.NewGreetingService(repo, "Hello")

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
			if repo.Len() != 1 {
				t.Errorf("stored greetings = %d, want 1", repo.Len())
			}
		})
	}
}
