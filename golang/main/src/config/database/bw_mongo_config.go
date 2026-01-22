package database

import (
	"context"
	"fmt"
	"sync"

	"github.com/bindways/bw_microservice_share/bw_helper/bw_error_helper"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	pool                          *pgxpool.Pool
	poolOnce                      sync.Once
	BwMicroserviceBankDatabaseUrl string = "postgres://admin:admin@localhost:5432/admin?sslmode=disable"
)

/**
 * Connect with postgres database
 * Check connection
 * TODO: cache connection to avoid create many
 */
func ConnectDatabase() *pgxpool.Pool {
	poolOnce.Do(func() {
		ctx := context.Background()
		var err error
		pool, err = pgxpool.New(context.Background(), BwMicroserviceBankDatabaseUrl)
		if err != nil {
			bw_error_helper.CheckPanic(err)
		}

		if err = pool.Ping(ctx); err != nil {
			bw_error_helper.CheckPanic(err)
		}

		fmt.Println("✅ Connected to PostgreSQL (pooled)!")
	})
	return pool
}
