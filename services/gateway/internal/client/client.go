// Package client holds the upstream gRPC client set the Gateway fans out to. The
// handlers depend on the generated client interfaces directly (identityv1.
// IdentityClient, etc.), so they are mockable without a hand-written wrapper.
package client

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	accountingv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/accounting"
	exchangev1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/exchange"
	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
)

// Clients bundles the three upstream gRPC clients.
type Clients struct {
	Identity   identityv1.IdentityClient
	Accounting accountingv1.AccountingClient
	Exchange   exchangev1.ExchangeClient

	conns []*grpc.ClientConn
}

// Dial opens insecure gRPC connections to the three services (TLS is a later
// phase concern) and returns the bundled client set.
func Dial(identityAddr, accountingAddr, exchangeAddr string) (*Clients, error) {
	creds := grpc.WithTransportCredentials(insecure.NewCredentials())

	identityConn, err := grpc.NewClient(identityAddr, creds)
	if err != nil {
		return nil, err
	}
	accountingConn, err := grpc.NewClient(accountingAddr, creds)
	if err != nil {
		identityConn.Close()
		return nil, err
	}
	exchangeConn, err := grpc.NewClient(exchangeAddr, creds)
	if err != nil {
		identityConn.Close()
		accountingConn.Close()
		return nil, err
	}

	return &Clients{
		Identity:   identityv1.NewIdentityClient(identityConn),
		Accounting: accountingv1.NewAccountingClient(accountingConn),
		Exchange:   exchangev1.NewExchangeClient(exchangeConn),
		conns:      []*grpc.ClientConn{identityConn, accountingConn, exchangeConn},
	}, nil
}

// Close shuts every upstream connection down.
func (c *Clients) Close() {
	for _, conn := range c.conns {
		_ = conn.Close()
	}
}
