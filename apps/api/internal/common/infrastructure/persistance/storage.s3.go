package common

import (
	"context"
	"fmt"
	"io"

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
}

// S3StorageRepository works with any S3-compatible store (AWS S3, MinIO,
// Cloudflare R2). Keep the bucket private: the API reads the files.
type S3StorageRepository struct {
	client *minio.Client
	bucket string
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

	return &S3StorageRepository{client: client, bucket: cfg.Bucket}, nil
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

func (r *S3StorageRepository) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := interfaces.ValidateStorageKey(key); err != nil {
		return nil, err
	}
	object, err := r.client.GetObject(ctx, r.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	// GetObject only fails on the first read; ask now.
	if _, err := object.Stat(); err != nil {
		object.Close()
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return nil, interfaces.ErrObjectNotFound
		}
		return nil, err
	}
	return object, nil
}
