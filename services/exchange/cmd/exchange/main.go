// Command exchange runs the Exchange gRPC service: FX quotes and conversions.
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
	exchangev1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/exchange"
	"github.com/aziemp66/saldo-learning-hub/pkg/grpckit"
	"github.com/aziemp66/saldo-learning-hub/pkg/logger"
	"github.com/aziemp66/saldo-learning-hub/pkg/serve"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/adapter"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/config"
	deliverygrpc "github.com/aziemp66/saldo-learning-hub/services/exchange/internal/delivery/grpc"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/repository/postgres"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/usecase"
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

	// Dial accounting for wallet verification and the delegated conversion write.
	accountingConn, err := grpc.NewClient(
		cfg.Upstreams.AccountingAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal("dial accounting", zap.Error(err))
	}
	defer accountingConn.Close()

	rateRepo := postgres.NewRateRepository(pool)
	accountingClient := accountingv1.NewAccountingClient(accountingConn)
	poster := adapter.NewAccountingPoster(accountingClient)

	uc := usecase.NewExchangeUsecase(rateRepo, poster)
	srv := deliverygrpc.NewServer(uc)

	grpcServer := grpc.NewServer(grpckit.UnaryInterceptors(log))
	exchangev1.RegisterExchangeServer(grpcServer, srv)

	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcServer, healthSrv)
	reflection.Register(grpcServer)

	if err := serve.GRPC(grpcServer, cfg.App.GRPCAddr, log); err != nil {
		log.Fatal("serve", zap.Error(err))
	}
}
