package report

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Storage defines the interface for report storage
type Storage interface {
	Upload(ctx context.Context, localPath, remotePath string) (string, error)
	Download(ctx context.Context, remotePath, localPath string) error
	GetURL(ctx context.Context, remotePath string) (string, error)
}

// LocalStorage implements local filesystem storage
type LocalStorage struct {
	basePath string
	logger   *zap.Logger
}

// NewLocalStorage creates a new local storage
func NewLocalStorage(basePath string) Storage {
	return &LocalStorage{
		basePath: basePath,
		logger:   logger.Get(),
	}
}

// Upload copies file to local storage
func (ls *LocalStorage) Upload(ctx context.Context, localPath, remotePath string) (string, error) {
	destPath := filepath.Join(ls.basePath, remotePath)

	// Create directory if not exists
	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Copy file
	source, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to open source file: %w", err)
	}
	defer source.Close()

	dest, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dest.Close()

	if _, err := io.Copy(dest, source); err != nil {
		return "", fmt.Errorf("failed to copy file: %w", err)
	}

	ls.logger.Info("File uploaded to local storage",
		zap.String("local_path", localPath),
		zap.String("dest_path", destPath),
	)

	return destPath, nil
}

// Download copies file from local storage
func (ls *LocalStorage) Download(ctx context.Context, remotePath, localPath string) error {
	srcPath := filepath.Join(ls.basePath, remotePath)
	return copyFile(srcPath, localPath)
}

// GetURL returns the local file path
func (ls *LocalStorage) GetURL(ctx context.Context, remotePath string) (string, error) {
	return filepath.Join(ls.basePath, remotePath), nil
}

// MinIOStorage implements MinIO/S3 storage
type MinIOStorage struct {
	client     *minio.Client
	bucketName string
	logger     *zap.Logger
}

// MinIOConfig contains MinIO connection configuration
type MinIOConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	BucketName      string
	UseSSL          bool
}

// NewMinIOStorage creates a new MinIO storage
func NewMinIOStorage(config MinIOConfig) (Storage, error) {
	// Initialize MinIO client
	client, err := minio.New(config.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.AccessKeyID, config.SecretAccessKey, ""),
		Secure: config.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	// Check if bucket exists
	ctx := context.Background()
	exists, err := client.BucketExists(ctx, config.BucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		// Create bucket if it doesn't exist
		if err := client.MakeBucket(ctx, config.BucketName, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	return &MinIOStorage{
		client:     client,
		bucketName: config.BucketName,
		logger:     logger.Get(),
	}, nil
}

// Upload uploads file to MinIO
func (ms *MinIOStorage) Upload(ctx context.Context, localPath, remotePath string) (string, error) {
	// Upload file
	info, err := ms.client.FPutObject(ctx, ms.bucketName, remotePath, localPath, minio.PutObjectOptions{
		ContentType: getContentType(localPath),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload to MinIO: %w", err)
	}

	ms.logger.Info("File uploaded to MinIO",
		zap.String("local_path", localPath),
		zap.String("bucket", ms.bucketName),
		zap.String("object", remotePath),
		zap.Int64("size", info.Size),
	)

	// Return S3 URI
	return fmt.Sprintf("s3://%s/%s", ms.bucketName, remotePath), nil
}

// Download downloads file from MinIO
func (ms *MinIOStorage) Download(ctx context.Context, remotePath, localPath string) error {
	// Create directory if not exists
	localDir := filepath.Dir(localPath)
	if err := os.MkdirAll(localDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Download file
	if err := ms.client.FGetObject(ctx, ms.bucketName, remotePath, localPath, minio.GetObjectOptions{}); err != nil {
		return fmt.Errorf("failed to download from MinIO: %w", err)
	}

	ms.logger.Info("File downloaded from MinIO",
		zap.String("bucket", ms.bucketName),
		zap.String("object", remotePath),
		zap.String("local_path", localPath),
	)

	return nil
}

// GetURL returns a presigned URL for downloading
func (ms *MinIOStorage) GetURL(ctx context.Context, remotePath string) (string, error) {
	// Generate presigned URL (valid for 7 days)
	url, err := ms.client.PresignedGetObject(ctx, ms.bucketName, remotePath, 7*24*3600, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return url.String(), nil
}

// Helper functions

func copyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	return err
}

func getContentType(filename string) string {
	ext := filepath.Ext(filename)
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".html":
		return "text/html"
	case ".json":
		return "application/json"
	default:
		return "application/octet-stream"
	}
}

// UploadBytes uploads byte data to storage
func UploadBytes(ctx context.Context, storage Storage, data []byte, remotePath string) (string, error) {
	// Create temporary file
	tmpFile, err := os.CreateTemp("", "report-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	// Write data to temp file
	if _, err := tmpFile.Write(data); err != nil {
		return "", fmt.Errorf("failed to write to temp file: %w", err)
	}

	// Upload
	return storage.Upload(ctx, tmpFile.Name(), remotePath)
}

// GetStorageFromEnv creates storage based on environment variables
func GetStorageFromEnv() (Storage, error) {
	storageType := os.Getenv("COGNINEXUS_STORAGE_TYPE")

	switch storageType {
	case "minio", "s3":
		config := MinIOConfig{
			Endpoint:        os.Getenv("COGNINEXUS_MINIO_ENDPOINT"),
			AccessKeyID:     os.Getenv("COGNINEXUS_MINIO_ACCESS_KEY"),
			SecretAccessKey: os.Getenv("COGNINEXUS_MINIO_SECRET_KEY"),
			BucketName:      os.Getenv("COGNINEXUS_MINIO_BUCKET"),
			UseSSL:          os.Getenv("COGNINEXUS_MINIO_USE_SSL") == "true",
		}

		// Set defaults
		if config.Endpoint == "" {
			config.Endpoint = "minio.cogninexus.svc.cluster.local:9000"
		}
		if config.BucketName == "" {
			config.BucketName = "cogninexus-reports"
		}
		if config.AccessKeyID == "" {
			config.AccessKeyID = "minio"
		}
		if config.SecretAccessKey == "" {
			config.SecretAccessKey = "minio123"
		}

		return NewMinIOStorage(config)

	case "local", "":
		basePath := os.Getenv("COGNINEXUS_STORAGE_PATH")
		if basePath == "" {
			basePath = "/output"
		}
		return NewLocalStorage(basePath), nil

	default:
		return nil, fmt.Errorf("unsupported storage type: %s", storageType)
	}
}
