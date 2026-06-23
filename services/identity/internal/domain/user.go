// Package domain holds the Identity bounded context's pure types and the
// interfaces that invert its dependencies (consumer-defined ports).
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// User is the Identity aggregate root.
type User struct {
	ID        uuid.UUID // internal v7
	PublicID  uuid.UUID // external v4
	Email     string
	FullName  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// UserRepository persists users. Methods take explicit fields, not structs.
type UserRepository interface {
	Create(ctx context.Context, id, publicID uuid.UUID, email, fullName string) (User, error)
	GetByID(ctx context.Context, id uuid.UUID) (User, error)
	GetByPublicID(ctx context.Context, publicID uuid.UUID) (User, error)
	List(ctx context.Context, limit, offset int32) ([]User, error)
	UpdateName(ctx context.Context, id uuid.UUID, fullName string) (User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// UserUsecase is the business-logic port the delivery layer depends on.
type UserUsecase interface {
	Create(ctx context.Context, email, fullName string) (User, error)
	Get(ctx context.Context, id uuid.UUID) (User, error)
	GetByPublicID(ctx context.Context, publicID uuid.UUID) (User, error)
	List(ctx context.Context, page, size int32) ([]User, error)
	Rename(ctx context.Context, id uuid.UUID, fullName string) (User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
