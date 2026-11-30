package service

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"github.com/du0wen/kiosk/internal/server/config"
	"github.com/du0wen/kiosk/internal/server/db"
	"github.com/du0wen/kiosk/internal/server/db/sqlc"
	"github.com/du0wen/kiosk/internal/server/protection"
	"github.com/du0wen/kiosk/internal/server/renderclient"
	"github.com/du0wen/kiosk/internal/server/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	mu       sync.RWMutex
	cfg      *config.RuntimeConfig
	pool     *pgxpool.Pool
	queries  *sqlc.Queries
	limiter  protection.Limiter
	renderer *renderclient.Client
	quotas   protection.QuotaLimits
}

func New(cfg *config.RuntimeConfig, pool *pgxpool.Pool) *Service {
	var q *sqlc.Queries
	if pool != nil {
		q = sqlc.New(pool)
	}
	return &Service{
		cfg:      cfg,
		pool:     pool,
		queries:  q,
		limiter:  protection.NewLimiter(cfg.RedisURL),
		renderer: renderclient.New(cfg.RenderServiceURL, cfg.RenderSecret),
		quotas:   protection.DefaultQuotas(),
	}
}

func (s *Service) Config() *config.RuntimeConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func (s *Service) Limiter() protection.Limiter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.limiter
}

func (s *Service) Renderer() *renderclient.Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.renderer
}

func (s *Service) Quotas() protection.QuotaLimits {
	return s.quotas
}

// Reconfigure swaps the runtime config and database pool atomically (used by setup wizard).
func (s *Service) Reconfigure(cfg *config.RuntimeConfig, pool *pgxpool.Pool) {
	s.mu.Lock()
	oldPool := s.pool
	s.cfg = cfg
	s.pool = pool
	if pool != nil {
		s.queries = sqlc.New(pool)
	} else {
		s.queries = nil
	}
	s.limiter = protection.NewLimiter(cfg.RedisURL)
	s.renderer = renderclient.New(cfg.RenderServiceURL, cfg.RenderSecret)
	s.mu.Unlock()
	if oldPool != nil && oldPool != pool {
		oldPool.Close()
	}
}

func (s *Service) SetAllowPublicSignup(allow bool) {
	s.mu.Lock()
	s.cfg.AllowPublicSignup = allow
	s.mu.Unlock()
}

func (s *Service) dbState() (*pgxpool.Pool, *sqlc.Queries, *config.RuntimeConfig, *Error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.pool == nil || s.queries == nil {
		return nil, nil, s.cfg, Unavailable("setup_required", "Database is not initialized yet")
	}
	return s.pool, s.queries, s.cfg, nil
}

func (s *Service) EnsureDefaultLocalStorageProfile(ctx context.Context) (sqlc.StorageProfile, error) {
	_, q, cfg, errDB := s.dbState()
	if errDB != nil {
		return sqlc.StorageProfile{}, errDB
	}
	prof, err := q.GetDefaultStorageProfile(ctx)
	if err == nil {
		return prof, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return sqlc.StorageProfile{}, err
	}

	rawCfg, _ := json.Marshal(map[string]any{"rootPath": cfg.StorageLocalDir})
	sealed, err := storage.SealCredentials(cfg.StorageSecret, map[string]any{})
	if err != nil {
		return sqlc.StorageProfile{}, err
	}
	created, err := q.CreateStorageProfile(ctx, sqlc.CreateStorageProfileParams{
		ID:                    db.NewPGUUIDv7(),
		Name:                  "Default Local Storage",
		Provider:              "filesystem",
		Config:                rawCfg,
		CredentialsCiphertext: sealed.Ciphertext,
		CredentialsIv:         sealed.IV,
		CredentialsTag:        sealed.Tag,
		CredentialKeyVersion:  sealed.KeyVersion,
		Enabled:               true,
		IsDefault:             true,
		Status:                "healthy",
	})
	if err != nil {
		// Handle concurrent creation race
		if existing, getErr := q.GetDefaultStorageProfile(ctx); getErr == nil {
			return existing, nil
		}
		return sqlc.StorageProfile{}, err
	}
	return created, nil
}

func (s *Service) openStoreForProfile(prof sqlc.StorageProfile) (storage.Store, error) {
	cfg := s.Config()
	var cfgMap map[string]any
	if len(prof.Config) > 0 {
		_ = json.Unmarshal(prof.Config, &cfgMap)
	}
	creds, err := storage.OpenCredentials(cfg.StorageSecret, storage.SealedCredentials{
		Ciphertext: prof.CredentialsCiphertext,
		IV:         prof.CredentialsIv,
		Tag:        prof.CredentialsTag,
		KeyVersion: prof.CredentialKeyVersion,
	})
	if err != nil {
		return nil, err
	}
	return storage.NewStoreFromProfile(prof.Provider, cfgMap, creds)
}

func (s *Service) PutHTMLContent(ctx context.Context, orgID pgtype.UUID, htmlBytes []byte) (sqlc.PageContent, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return sqlc.PageContent{}, errDB
	}
	hash, size, err := storage.ComputeContentHash(htmlBytes)
	if err != nil {
		if errors.Is(err, storage.ErrEmptyContent) {
			return sqlc.PageContent{}, BadRequest("Empty body")
		}
		if errors.Is(err, storage.ErrPageTooLarge) {
			return sqlc.PageContent{}, TooLarge("HTML payload exceeds 2 MiB limit")
		}
		return sqlc.PageContent{}, BadRequest(err.Error())
	}

	prof, err := s.EnsureDefaultLocalStorageProfile(ctx)
	if err != nil {
		return sqlc.PageContent{}, Unavailable("storage_unavailable", "Content storage is unavailable")
	}
	store, err := s.openStoreForProfile(prof)
	if err != nil {
		return sqlc.PageContent{}, Unavailable("storage_unavailable", "Content storage is unavailable")
	}

	key := storage.ObjectKey(db.UUIDString(orgID), hash)
	if err := store.Put(ctx, key, htmlBytes); err != nil {
		return sqlc.PageContent{}, Unavailable("storage_unavailable", "Content storage is unavailable")
	}

	pc, err := q.UpsertPageContent(ctx, sqlc.UpsertPageContentParams{
		ID:               db.NewPGUUIDv7(),
		OrganizationID:   orgID,
		StorageProfileID: prof.ID,
		ObjectKey:        key,
		ContentHash:      hash,
		SizeBytes:        int32(size),
	})
	if err != nil {
		return sqlc.PageContent{}, Internal("failed to record page content")
	}
	return pc, nil
}

func (s *Service) GetHTMLContent(ctx context.Context, contentID pgtype.UUID) (string, *Error) {
	if !contentID.Valid {
		return "", NotFound("Content not found")
	}
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return "", errDB
	}
	pc, err := q.GetPageContentByID(ctx, contentID)
	if err != nil {
		return "", NotFound("Content not found")
	}
	if prof, pErr := q.GetStorageProfileByID(ctx, pc.StorageProfileID); pErr == nil && prof.Enabled {
		if store, sErr := s.openStoreForProfile(prof); sErr == nil {
			if raw, gErr := store.Get(ctx, pc.ObjectKey); gErr == nil {
				return string(raw), nil
			}
		}
	}
	replicas, rErr := q.ListEnabledPageContentReplicas(ctx, sqlc.ListEnabledPageContentReplicasParams{
		OrganizationID: pc.OrganizationID,
		ContentHash:    pc.ContentHash,
	})
	if rErr == nil {
		for _, rep := range replicas {
			if rep.ID == pc.ID {
				continue
			}
			prof, pErr := q.GetStorageProfileByID(ctx, rep.StorageProfileID)
			if pErr != nil || !prof.Enabled {
				continue
			}
			store, sErr := s.openStoreForProfile(prof)
			if sErr != nil {
				continue
			}
			if raw, gErr := store.Get(ctx, rep.ObjectKey); gErr == nil {
				return string(raw), nil
			}
		}
	}
	return "", Unavailable("storage_unavailable", "Content object unavailable")
}

func (s *Service) RecordAudit(ctx context.Context, orgID pgtype.UUID, actorID pgtype.UUID, actorEmail, action, targetType, targetID, summary string) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return
	}
	if len(summary) > 300 {
		summary = summary[:300]
	}
	_ = q.InsertOrgAuditLog(ctx, sqlc.InsertOrgAuditLogParams{
		ID:             db.NewPGUUIDv7(),
		OrganizationID: orgID,
		ActorUserID:    actorID,
		ActorEmail:     pgText(actorEmail),
		Action:         action,
		TargetType:     pgText(targetType),
		TargetID:       pgText(targetID),
		Summary:        pgText(summary),
	})
}

func pgText(v string) pgtype.Text {
	if v == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: v, Valid: true}
}

func textVal(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}
