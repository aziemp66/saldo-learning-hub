// Command accounting runs the Accounting gRPC service: wallets and double-entry ledger.
package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	accountingv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/accounting"
	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
	"github.com/aziemp66/saldo-learning-hub/pkg/grpckit"
	"github.com/aziemp66/saldo-learning-hub/pkg/logger"
	"github.com/aziemp66/saldo-learning-hub/pkg/serve"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/adapter"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/config"
	deliverygrpc "github.com/aziemp66/saldo-learning-hub/services/accounting/internal/delivery/grpc"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/repository/postgres"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic("load config: " + err.Error())
	}

	log, err := logger.New(cfg.Log)
	if err != nil {
		panic("init logger: " + err.Error())
	}
	defer func() { _ = log.Sync() }()

	pool, err := pgxpool.New(context.Background(), cfg.DSN())
	if err != nil {
		log.Fatal("connect db", zap.Error(err))
	}
	defer pool.Close()
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal("ping db", zap.Error(err))
	}

	// Dial the Identity service for user verification on account creation.
	identityConn, err := grpc.NewClient(
		cfg.Upstreams.IdentityAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal("dial identity", zap.Error(err))
	}
	defer identityConn.Close()

	// Wire ports → adapters → repositories → usecases → delivery.
	accountRepo := postgres.NewAccountRepository(pool)
	ledgerRepo := postgres.NewLedgerRepository(pool)
	systemWallets := adapter.NewSystemWallets()
	identityClient := identityv1.NewIdentityClient(identityConn)
	userVerifier := adapter.NewIdentityVerifier(identityClient)

	accountUC := usecase.NewAccountUsecase(accountRepo, userVerifier)
	ledgerUC := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, systemWallets)

	srv := deliverygrpc.NewServer(accountUC, ledgerUC)

	grpcServer := grpc.NewServer(grpckit.UnaryInterceptors(log))
	accountingv1.RegisterAccountingServer(grpcServer, srv)

	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcServer, healthSrv)
	reflection.Register(grpcServer)

	if err := serve.GRPC(grpcServer, cfg.App.GRPCAddr, log); err != nil {
		log.Fatal("serve", zap.Error(err))
	}
}
