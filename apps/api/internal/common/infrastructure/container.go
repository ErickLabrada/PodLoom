package infrastructure

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure/persistance"
)

type Container struct {
	Db      *pgxpool.Pool
	Cache   interfaces.CacheRepository
	Storage interfaces.StorageRepository
	// Set only when files are kept on this server; the API serves it at /static/.
	StaticDir string
	Config    config
}

func NewContainer(ctx context.Context) (*Container, error) {
	appPort := getEnv("APP_PORT", "8080")
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DB_URL is required")
	}
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		return nil, fmt.Errorf("REDIS_URL is required")
	}
	jwtSecret := getEnv("JWT_SECRET_KEY", "dev-secret-change-me")

	accessTTL, err := getDuration("ACCESS_TOKEN_TTL", 15*time.Minute)
	if err != nil {
		return nil, err
	}
	refreshTTL, err := getDuration("REFRESH_TOKEN_TTL", 7*24*time.Hour)
	if err != nil {
		return nil, err
	}
	permissionGrace, err := getDuration("PERMISSION_CACHE_GRACE", time.Minute)
	if err != nil {
		return nil, err
	}

	cfg := config{
		Addr: ":" + appPort,
		Db: dbconfig{
			dsn: dbURL,
		},
		JwtSecret:            jwtSecret,
		AccessTokenTTL:       accessTTL,
		RefreshTokenTTL:      refreshTTL,
		PermissionCacheGrace: permissionGrace,
	}

	pool, err := pgxpool.New(ctx, cfg.Db.dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	cache, err := repository.NewCacheRepository(ctx, redisURL)
	if err != nil {
		pool.Close()
		return nil, err
	}

	storage, staticDir, err := newStorage(ctx)
	if err != nil {
		pool.Close()
		_ = cache.Close()
		return nil, err
	}

	return &Container{
		Config:    cfg,
		Db:        pool,
		Cache:     cache,
		Storage:   storage,
		StaticDir: staticDir,
	}, nil
}

func (c *Container) Close() {
	if c == nil {
		return
	}

	if c.Db != nil {
		c.Db.Close()
	}

	if c.Cache != nil {
		_ = c.Cache.Close()
	}
}

type config struct {
	Addr                 string
	Db                   dbconfig
	JwtSecret            string
	AccessTokenTTL       time.Duration
	RefreshTokenTTL      time.Duration
	PermissionCacheGrace time.Duration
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

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 15m or 168h", key)
	}
	return d, nil
}

// S3-compatible storage when S3_ENDPOINT and S3_BUCKET are set, otherwise
// files on this server's disk (STORAGE_LOCAL_DIR), served at /static/.
func newStorage(ctx context.Context) (interfaces.StorageRepository, string, error) {
	endpoint := os.Getenv("S3_ENDPOINT")
	bucket := os.Getenv("S3_BUCKET")
	if endpoint != "" && bucket != "" {
		useSSL, err := strconv.ParseBool(getEnv("S3_USE_SSL", "true"))
		if err != nil {
			return nil, "", fmt.Errorf("S3_USE_SSL must be true or false")
		}
		s3, err := repository.NewS3StorageRepository(ctx, repository.S3Config{
			Endpoint:  endpoint,
			Bucket:    bucket,
			AccessKey: os.Getenv("S3_ACCESS_KEY"),
			SecretKey: os.Getenv("S3_SECRET_KEY"),
			Region:    os.Getenv("S3_REGION"),
			UseSSL:    useSSL,
			PublicURL: os.Getenv("S3_PUBLIC_URL"),
		})
		if err != nil {
			return nil, "", err
		}
		fmt.Printf("Storage: S3-compatible bucket %q at %s\n", bucket, endpoint)
		return s3, "", nil
	}

	local, err := repository.NewLocalStorageRepository(
		getEnv("STORAGE_LOCAL_DIR", "./storage"),
		getEnv("PUBLIC_API_URL", "http://localhost:8080"),
	)
	if err != nil {
		return nil, "", err
	}
	fmt.Printf("Storage: local directory %s, served at /static/\n", local.Dir())
	return local, local.Dir(), nil
}
