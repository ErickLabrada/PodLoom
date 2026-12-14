package infrastructure

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	Db     *pgxpool.Pool
	Config config
}

func NewContainer(ctx context.Context) (*Container, error) {
	appPort := getEnv("APP_PORT", "8080")
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DB_URL is required")
	}
	jwtSecret := getEnv("JWT_SECRET_KEY", "dev-secret-change-me")

	cfg := config{
		Addr: ":" + appPort,
		Db: dbconfig{
			dsn: dbURL,
		},
		JwtSecret: jwtSecret,
	}

	pool, err := pgxpool.New(ctx, cfg.Db.dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &Container{
		Config: cfg,
		Db:     pool,
	}, nil
}

func (c *Container) Close() {
	if c == nil {
		return
	}

	if c.Db != nil {
		c.Db.Close()
	}
}

type config struct {
	Addr      string
	Db        dbconfig
	JwtSecret string
}

type dbconfig struct {
	dsn string
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
