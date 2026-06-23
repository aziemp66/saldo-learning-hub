// Package adapter contains outbound adapters that implement the Accounting
// domain ports: the Identity gRPC verifier and the seeded system-wallet resolver.
package adapter

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
)

// identityVerifier implements domain.UserVerifier over the Identity gRPC client.
type identityVerifier struct{ client identityv1.IdentityClient }

// NewIdentityVerifier adapts the Identity gRPC client to the UserVerifier port.
func NewIdentityVerifier(client identityv1.IdentityClient) domain.UserVerifier {
	return &identityVerifier{client: client}
}

// ResolveUser verifies the user exists by public id and returns the internal id.
// A NOT_FOUND from Identity becomes domain.ErrNotFound so the usecase can map it
// to FAILED_PRECONDITION on account creation.
func (v *identityVerifier) ResolveUser(ctx context.Context, userPublicID uuid.UUID) (uuid.UUID, error) {
	u, err := v.client.GetUserByPublicID(ctx, &identityv1.GetUserByPublicIDRequest{PublicId: userPublicID.String()})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return uuid.Nil, domainerr.ErrNotFound
		}
		return uuid.Nil, err
	}
	id, err := uuid.Parse(u.GetId())
	if err != nil {
		return uuid.Nil, errors.New("identity returned an invalid user id")
	}
	return id, nil
}
