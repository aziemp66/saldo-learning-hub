// Command gateway runs the BFF: a Gin REST edge that fans out to the identity,
// accounting and exchange gRPC services. It holds no database.
package main

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/aziemp66/saldo-learning-hub/pkg/logger"
	"github.com/aziemp66/saldo-learning-hub/pkg/serve"
	"github.com/aziemp66/saldo-learning-hub/services/gateway/internal/client"
	"github.com/aziemp66/saldo-learning-hub/services/gateway/internal/config"
	deliveryhttp "github.com/aziemp66/saldo-learning-hub/services/gateway/internal/delivery/http"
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

	clients, err := client.Dial(
		cfg.Upstreams.IdentityAddr,
		cfg.Upstreams.AccountingAddr,
		cfg.Upstreams.ExchangeAddr,
	)
	if err != nil {
		log.Fatal("dial upstreams", zap.Error(err))
	}
	defer clients.Close()

	handler := deliveryhttp.NewHandler(clients.Identity, clients.Accounting, clients.Exchange)
	router := deliveryhttp.NewRouter(handler, log)

	srv := &http.Server{Addr: cfg.App.HTTPAddr, Handler: router}
	if err := serve.HTTP(srv, log); err != nil {
		log.Fatal("serve", zap.Error(err))
	}
}
