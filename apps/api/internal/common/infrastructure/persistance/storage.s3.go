package common

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
)

type S3Config struct {
	Endpoint  string
	Bucket    string
	AccessKey string
	SecretKey string
	Region    string
	UseSSL    bool
	PublicURL string
}

// S3StorageRepository works with any S3-compatible store (AWS S3, MinIO,
// Cloudflare R2). Files must be publicly readable at PublicURL/<key>.
type S3StorageRepository struct {
	client    *minio.Client
	bucket    string
	publicURL string
}

func NewS3StorageRepository(ctx context.Context, cfg S3Config) (*S3StorageRepository, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("creating s3 client: %w", err)
	}

	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("checking s3 bucket: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("s3 bucket %q does not exist", cfg.Bucket)
	}

	publicURL := strings.TrimRight(cfg.PublicURL, "/")
	if publicURL == "" {
		scheme := "http"
		if cfg.UseSSL {
			scheme = "https"
		}
		publicURL = fmt.Sprintf("%s://%s/%s", scheme, cfg.Endpoint, cfg.Bucket)
	}

	return &S3StorageRepository{client: client, bucket: cfg.Bucket, publicURL: publicURL}, nil
}

func (r *S3StorageRepository) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	if err := interfaces.ValidateStorageKey(key); err != nil {
		return err
	}
	_, err := r.client.PutObject(ctx, r.bucket, key, body, size, minio.PutObjectOptions{ContentType: contentType})
	return err
}

func (r *S3StorageRepository) Delete(ctx context.Context, key string) error {
	if err := interfaces.ValidateStorageKey(key); err != nil {
		return err
	}
	return r.client.RemoveObject(ctx, r.bucket, key, minio.RemoveObjectOptions{})
}

func (r *S3StorageRepository) URL(key string) string {
	if key == "" {
		return ""
	}
	return r.publicURL + "/" + key
}
