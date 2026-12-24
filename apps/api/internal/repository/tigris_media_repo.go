package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
)

type S3MediaConfig struct {
	Bucket    string
	Endpoint  string
	Region    string
	AccessKey string
	SecretKey string
}

// S3MediaStore stores uploaded images in Tigris (Fly.io S3-compatible global object storage)
// or any S3-compatible bucket (MinIO, R2, AWS S3), with optional read fallback for legacy rows.
type S3MediaStore struct {
	client   *s3.Client
	bucket   string
	fallback MediaStore
}

func NewS3MediaStore(ctx context.Context, cfg S3MediaConfig, fallback MediaStore) (*S3MediaStore, error) {
	region := cfg.Region
	if region == "" {
		region = "auto"
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("load aws/tigris config: %w", err)
	}

	usePathStyle := strings.Contains(cfg.Endpoint, "localhost") || strings.Contains(cfg.Endpoint, "127.0.0.1") || strings.Contains(cfg.Endpoint, "minio")

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		}
		o.UsePathStyle = usePathStyle
		// Required for full compatibility with Tigris & third-party S3 endpoints
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	})

	return &S3MediaStore{
		client:   client,
		bucket:   cfg.Bucket,
		fallback: fallback,
	}, nil
}

func (s *S3MediaStore) SaveImage(ctx context.Context, userID, kind, contentType string, data []byte) (*MediaAsset, error) {
	id := uuid.NewString()
	key := "media/" + id

	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:       aws.String(s.bucket),
		Key:          aws.String(key),
		Body:         bytes.NewReader(data),
		ContentType:  aws.String(contentType),
		CacheControl: aws.String("public, max-age=31536000, immutable"),
		Metadata: map[string]string{
			"user_id": userID,
			"kind":    kind,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("put object to tigris/s3: %w", err)
	}

	return &MediaAsset{
		ID:          id,
		UserID:      userID,
		Kind:        kind,
		ContentType: contentType,
		SizeBytes:   len(data),
		CreatedAt:   time.Now().UTC(),
	}, nil
}

func (s *S3MediaStore) GetImage(ctx context.Context, id string) (*MediaAsset, error) {
	key := "media/" + id
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var noSuchKey *types.NoSuchKey
		if errors.As(err, &noSuchKey) || strings.Contains(err.Error(), "NoSuchKey") || strings.Contains(err.Error(), "404") {
			if s.fallback != nil {
				return s.fallback.GetImage(ctx, id)
			}
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get object from tigris/s3: %w", err)
	}
	defer out.Body.Close()

	data, err := io.ReadAll(io.LimitReader(out.Body, 6<<20))
	if err != nil {
		return nil, fmt.Errorf("read tigris/s3 object body: %w", err)
	}

	ct := "application/octet-stream"
	if out.ContentType != nil && *out.ContentType != "" {
		ct = *out.ContentType
	}

	return &MediaAsset{
		ID:          id,
		ContentType: ct,
		SizeBytes:   len(data),
		Data:        data,
	}, nil
}
