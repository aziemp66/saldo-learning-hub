//go:build integration

// Integration tests run against a real, ephemeral Postgres started via
// testcontainers -- something the mocked-Querier unit tests cannot do. They
// prove the SQL, the migrations, and (crucially) the FOR UPDATE serialization
// guard behave correctly under real concurrency.
//
// Run with: go test -race -tags=integration ./...   (requires Docker)
package postgres_test

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	idpkg "github.com/aziemp66/saldo-learning-hub/pkg/id"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/repository/postgres"
)

// startPostgres boots postgres:18.4-alpine, applies the service's real
// migrations (0001 + 0002), and returns a connected pool.
func startPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, "postgres:18.4-alpine",
		tcpostgres.WithDatabase("accounting_db"),
		tcpostgres.WithUsername("saldo"),
		tcpostgres.WithPassword("saldo"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	// Apply migrations in order (up files only).
	migDir := filepath.Join("..", "..", "..", "db", "migrations")
	for _, f := range []string{"0001_init.up.sql", "0002_fx_systemwallets.up.sql"} {
		sql, err := os.ReadFile(filepath.Join(migDir, f))
		require.NoError(t, err, "read migration %s", f)
		_, err = pool.Exec(ctx, string(sql))
		require.NoError(t, err, "apply migration %s", f)
	}
	return pool
}

// seedAccount inserts an active account and, when opening > 0, a seed posting
// crediting it, so its SUM(postings) balance equals opening.
func seedAccount(t *testing.T, pool *pgxpool.Pool, currency string, opening int64) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	accID := idpkg.NewInternal()
	_, err := pool.Exec(ctx,
		`INSERT INTO accounts (id, public_id, user_id, currency, status) VALUES ($1,$2,$3,$4,'active')`,
		accID, idpkg.NewPublic(), idpkg.NewInternal(), currency)
	require.NoError(t, err)

	if opening != 0 {
		entryID := idpkg.NewInternal()
		_, err = pool.Exec(ctx,
			`INSERT INTO journal_entries (id, public_id, reference, currency) VALUES ($1,$2,'seed',$3)`,
			entryID, idpkg.NewPublic(), currency)
		require.NoError(t, err)
		_, err = pool.Exec(ctx,
			`INSERT INTO postings (id, entry_id, account_id, amount, currency) VALUES ($1,$2,$3,$4,$5)`,
			idpkg.NewInternal(), entryID, accID, opening, currency)
		require.NoError(t, err)
	}
	return accID
}

// TestPostEntry_concurrentDebits_neverOverdraws fires 10 concurrent withdrawals
// of 80 against a balance of 100. The guardDebits FOR UPDATE row lock must
// serialize them so EXACTLY ONE succeeds -- proving the §13 lost-update guard.
func TestPostEntry_concurrentDebits_neverOverdraws(t *testing.T) {
	pool := startPostgres(t)
	repo := postgres.NewLedgerRepository(pool)

	user := seedAccount(t, pool, "USD", 100)
	sink := seedAccount(t, pool, "USD", 0)

	const workers = 10
	var wg sync.WaitGroup
	results := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- withdraw(pool, repo, user, sink, 80)
		}()
	}
	wg.Wait()
	close(results)

	wins := 0
	for err := range results {
		if err == nil {
			wins++
		}
	}
	require.Equal(t, 1, wins, "exactly one withdrawal of 80 may succeed from a balance of 100")

	// The winner leaves the account at 20; the SUM(postings) balance must match.
	var balance int64
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT COALESCE(SUM(amount),0) FROM postings WHERE account_id=$1`, user).Scan(&balance))
	require.Equal(t, int64(20), balance)
}

// withdraw posts a balanced double-entry (-amount from user, +amount to sink)
// through the real ledger repository, exercising guardDebits under the lock.
func withdraw(_ *pgxpool.Pool, repo domain.LedgerRepository, user, sink uuid.UUID, amount int64) error {
	postings := []domain.PostingInput{
		{ID: idpkg.NewInternal(), AccountID: user, Amount: -amount, Currency: "USD"},
		{ID: idpkg.NewInternal(), AccountID: sink, Amount: amount, Currency: "USD"},
	}
	_, err := repo.PostEntry(context.Background(),
		idpkg.NewInternal(), idpkg.NewPublic(), "withdraw", "USD", "", postings)
	return err
}
