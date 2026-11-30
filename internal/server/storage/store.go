package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

const MaxPageSizeBytes = 2 * 1024 * 1024 // 2 MiB

var (
	ErrEmptyContent   = errors.New("empty html content")
	ErrPageTooLarge   = errors.New("page content exceeds 2 MiB limit")
	ErrObjectNotFound = errors.New("storage object not found")
	ErrUnavailable    = errors.New("content storage unavailable")
)

type Store interface {
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	Exists(ctx context.Context, key string) (bool, error)
	Delete(ctx context.Context, key string) error
	Ping(ctx context.Context) error
}

func ComputeContentHash(data []byte) (string, int, error) {
	if len(bytesTrimSpace(data)) == 0 {
		return "", 0, ErrEmptyContent
	}
	if len(data) > MaxPageSizeBytes {
		return "", 0, ErrPageTooLarge
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), len(data), nil
}

func bytesTrimSpace(b []byte) string {
	return strings.TrimSpace(string(b))
}

func ObjectKey(orgID, contentHash string) string {
	prefix := "00"
	if len(contentHash) >= 2 {
		prefix = contentHash[:2]
	}
	return fmt.Sprintf("organizations/%s/%s/%s.html", orgID, prefix, contentHash)
}

func NewStoreFromProfile(provider string, cfg map[string]any, creds map[string]any) (Store, error) {
	strVal := func(m map[string]any, k string) string {
		if m == nil {
			return ""
		}
		v, _ := m[k].(string)
		return strings.TrimSpace(v)
	}
	boolVal := func(m map[string]any, k string) bool {
		if m == nil {
			return false
		}
		v, _ := m[k].(bool)
		return v
	}

	switch provider {
	case "filesystem":
		root := strVal(cfg, "rootPath")
		if root == "" {
			return nil, errors.New("filesystem rootPath is required")
		}
		return NewLocalStore(root)
	case "s3":
		return NewS3Store(S3Config{
			Endpoint:        strVal(cfg, "endpoint"),
			Region:          strVal(cfg, "region"),
			Bucket:          strVal(cfg, "bucket"),
			ForcePathStyle:  boolVal(cfg, "forcePathStyle"),
			AccessKeyID:     strVal(creds, "accessKeyId"),
			SecretAccessKey: strVal(creds, "secretAccessKey"),
			SessionToken:    strVal(creds, "sessionToken"),
		})
	case "vercel_blob":
		return NewVercelBlobStore(strVal(creds, "token"), strVal(cfg, "endpoint"))
	default:
		return nil, fmt.Errorf("unsupported storage provider %q", provider)
	}
}
