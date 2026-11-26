package storage

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Storage 是对象存储的持久化实现。
// 未配置 S3 时 client 为 nil，logic 通过 Configured 判断。
type Storage struct {
	client *minio.Client
	bucket string
}

// New 根据 S3 兼容配置创建对象存储客户端。
func New(endpoint, accessKey, secretKey, bucket string, useSSL bool, region string) (*Storage, error) {
	if endpoint == "" || accessKey == "" || secretKey == "" || bucket == "" {
		return &Storage{}, nil
	}
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
		Region: region,
	})
	if err != nil {
		return nil, err
	}
	return &Storage{client: client, bucket: bucket}, nil
}

// NewStorageFromEnv 按历史约定的 S3_* 环境变量约定创建存储，未配置时返回未配置的 Storage。
func NewFromEnv() (*Storage, error) {
	getenv := func(k string) string { return strings.TrimSpace(os.Getenv(k)) }
	return New(
		getenv("S3_ENDPOINT"), getenv("S3_ACCESS_KEY"), getenv("S3_SECRET_KEY"),
		getenv("S3_BUCKET"), strings.EqualFold(getenv("S3_USE_SSL"), "true"), getenv("S3_REGION"),
	)
}

func (s *Storage) Configured() bool { return s != nil && s.client != nil }

func (s *Storage) Put(ctx context.Context, key string, reader io.Reader, size int64, contentType string) (int64, error) {
	info, err := s.client.PutObject(ctx, s.bucket, key, reader, size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return 0, err
	}
	return info.Size, nil
}

func (s *Storage) Remove(ctx context.Context, key string) {
	_ = s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}

func (s *Storage) Get(ctx context.Context, key string) (*contract.AttachmentStoredObject, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	return contract.AttachmentNewStoredObject(obj, func() error {
		_, err := obj.Stat()
		return err
	}), nil
}
