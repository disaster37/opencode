// Package domain holds the business entities, the interfaces the domain needs,
// and the sentinel errors callers branch on. It imports no application package.
package domain

import (
	"context"
	"errors"
	"time"
)

// ErrEmptyName is returned when a greeting is requested without a name.
var ErrEmptyName = errors.New("empty name")

// Greeting is a core business entity.
type Greeting struct {
	Message   string
	CreatedAt time.Time
}

// GreetingRepository is the storage contract the domain needs. The domain owns
// this interface; internal/repository implements it.
type GreetingRepository interface {
	Save(ctx context.Context, greeting Greeting) error
	List(ctx context.Context) ([]Greeting, error)
}
