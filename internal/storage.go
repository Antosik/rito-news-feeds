package internal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type Store interface {
	DownloadFile(context.Context, string) (FeedFile, error)
	UploadFile(context.Context, FeedFile) error
}

type s3Store struct {
	client *s3.Client
	bucket string
}

var lambdaStore = sync.OnceValues(func() (Store, error) {
	bucket := os.Getenv("BUCKET_NAME")
	if bucket == "" {
		return nil, errors.New("missing BUCKET_NAME")
	}

	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion("us-east-1"))
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}

	return &s3Store{client: s3.NewFromConfig(cfg), bucket: bucket}, nil
})

func (s *s3Store) DownloadFile(ctx context.Context, key string) (FeedFile, error) {
	res, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key})
	if err != nil {
		var missing *types.NoSuchKey
		if errors.As(err, &missing) {
			return FeedFile{}, fs.ErrNotExist
		}
		return FeedFile{}, fmt.Errorf("get %s: %w", key, err)
	}
	defer res.Body.Close()

	const maxSize = 32 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, maxSize+1))
	if err != nil {
		return FeedFile{}, fmt.Errorf("read %s: %w", key, err)
	}
	if len(data) > maxSize {
		return FeedFile{}, fmt.Errorf("%s exceeds %d bytes", key, maxSize)
	}

	return FeedFile{Name: key, Buffer: data, MimeType: aws.ToString(res.ContentType)}, nil
}

func (s *s3Store) UploadFile(ctx context.Context, file FeedFile) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &s.bucket,
		Key:         &file.Name,
		Body:        bytes.NewReader(file.Buffer),
		ContentType: &file.MimeType,
	})
	if err != nil {
		return fmt.Errorf("put %s: %w", file.Name, err)
	}

	return nil
}
