package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/db"
	"github.com/du0wen/kiosk/internal/server/db/sqlc"
	"github.com/du0wen/kiosk/internal/server/protection"
	"github.com/du0wen/kiosk/internal/server/storage"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *Service) PageShellURL(publicID string) string {
	return strings.TrimRight(s.Config().AppOrigin, "/") + "/v/" + publicID
}

func (s *Service) PageRawURL(publicID string) string {
	return strings.TrimRight(s.Config().ServeOrigin, "/") + "/p/" + publicID
}

func validateVisibility(v string) (string, *Error) {
	if v == "" {
		return "", nil
	}
	if v != "org" && v != "public" {
		return "", BadRequest("visibility must be 'org' or 'public'")
	}
	return v, nil
}

func (s *Service) assertPublicAllowed(ctx context.Context, q *sqlc.Queries, oid pgtype.UUID, visibility string) *Error {
	if visibility != "public" {
		return nil
	}
	st := s.loadEffectiveOrgSettings(ctx, q, oid)
	if !st.AllowPublicPages {
		return Forbidden("Public page sharing is disabled by organization policy")
	}
	return nil
}

func (s *Service) CreatePage(ctx context.Context, caller *auth.Caller, htmlBytes []byte, title, visibility string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	vis, vErr := validateVisibility(visibility)
	if vErr != nil {
		return nil, vErr
	}
	if vis == "" {
		vis = "org"
	}
	oid, err := db.ParseUUID(caller.OrganizationID)
	if err != nil || !oid.Valid {
		return nil, BadRequest("No active organization")
	}
	if pErr := s.assertPublicAllowed(ctx, q, oid, vis); pErr != nil {
		return nil, pErr
	}

	usage, _ := q.GetOrgUsageSummary(ctx, oid)
	if int(usage.PageCount) >= s.quotas.MaxPages {
		return nil, QuotaExceeded("maxPages", int64(usage.PageCount), int64(s.quotas.MaxPages))
	}
	if usage.StorageBytes+int64(len(htmlBytes)) > s.quotas.MaxStorageBytes {
		return nil, QuotaExceeded("maxStorageBytes", usage.StorageBytes, s.quotas.MaxStorageBytes)
	}

	pc, cErr := s.PutHTMLContent(ctx, oid, htmlBytes)
	if cErr != nil {
		return nil, cErr
	}
	uid, _ := db.ParseUUID(caller.UserID)
	cleanTitle := strings.TrimSpace(title)
	page, err := q.CreatePage(ctx, sqlc.CreatePageParams{
		ID:               db.NewPGUUIDv7(),
		PublicID:         db.NewPublicID(),
		OrganizationID:   oid,
		CreatedBy:        uid,
		Title:            pgText(cleanTitle),
		CurrentContentID: pc.ID,
		SizeBytes:        pc.SizeBytes,
		ContentHash:      pgText(pc.ContentHash),
		Visibility:       vis,
	})
	if err != nil {
		return nil, Internal("failed to create page")
	}
	_, _ = q.CreatePageVersion(ctx, sqlc.CreatePageVersionParams{
		ID:        db.NewPGUUIDv7(),
		PageID:    page.ID,
		ContentID: pc.ID,
		Title:     page.Title,
		EditedBy:  uid,
	})
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, "page.publish", "page", page.PublicID, cleanTitle)
	return map[string]any{
		"id":         page.PublicID,
		"url":        s.PageShellURL(page.PublicID),
		"rawUrl":     s.PageRawURL(page.PublicID),
		"visibility": page.Visibility,
		"createdAt":  page.CreatedAt,
	}, nil
}

func (s *Service) UpdatePage(ctx context.Context, caller *auth.Caller, publicID string, htmlBytes []byte, title, visibility string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	vis, vErr := validateVisibility(visibility)
	if vErr != nil {
		return nil, vErr
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	existing, err := q.GetPageByPublicIDAndOrg(ctx, sqlc.GetPageByPublicIDAndOrgParams{
		PublicID: publicID, OrganizationID: oid,
	})
	if err != nil {
		return nil, NotFound("Page not found")
	}
	if !auth.Can(caller.Role, auth.PermPageEdit, db.UUIDString(existing.CreatedBy) == caller.UserID) {
		return nil, Forbidden("Insufficient permissions")
	}
	if pErr := s.assertPublicAllowed(ctx, q, oid, vis); pErr != nil {
		return nil, pErr
	}

	pc, cErr := s.PutHTMLContent(ctx, oid, htmlBytes)
	if cErr != nil {
		return nil, cErr
	}
	uid, _ := db.ParseUUID(caller.UserID)
	updated, err := q.UpdatePageContent(ctx, sqlc.UpdatePageContentParams{
		PublicID:         publicID,
		OrganizationID:   oid,
		CurrentContentID: pc.ID,
		SizeBytes:        pc.SizeBytes,
		ContentHash:      pgText(pc.ContentHash),
		Title:            pgText(strings.TrimSpace(title)),
		Visibility:       pgText(vis),
		UpdatedBy:        uid,
	})
	if err != nil {
		return nil, NotFound("Page not found")
	}
	_, _ = q.CreatePageVersion(ctx, sqlc.CreatePageVersionParams{
		ID:        db.NewPGUUIDv7(),
		PageID:    updated.ID,
		ContentID: pc.ID,
		Title:     updated.Title,
		EditedBy:  uid,
	})
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, "page.update", "page", publicID, textVal(updated.Title))
	return map[string]any{
		"id":         updated.PublicID,
		"url":        s.PageShellURL(updated.PublicID),
		"rawUrl":     s.PageRawURL(updated.PublicID),
		"visibility": updated.Visibility,
		"updatedAt":  updated.UpdatedAt,
	}, nil
}

func (s *Service) GetPage(ctx context.Context, caller *auth.Caller, publicID string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	p, err := q.GetPageByPublicIDAndOrg(ctx, sqlc.GetPageByPublicIDAndOrgParams{
		PublicID: publicID, OrganizationID: oid,
	})
	if err != nil {
		return nil, NotFound("Page not found")
	}
	return map[string]any{
		"id":         p.PublicID,
		"url":        s.PageShellURL(p.PublicID),
		"rawUrl":     s.PageRawURL(p.PublicID),
		"title":      textPtr(p.Title),
		"visibility": p.Visibility,
		"sizeBytes":  p.SizeBytes,
		"viewCount":  p.ViewCount,
		"createdBy":  db.UUIDString(p.CreatedBy),
		"createdAt":  p.CreatedAt,
		"updatedAt":  p.UpdatedAt,
	}, nil
}

func (s *Service) PatchPage(ctx context.Context, caller *auth.Caller, publicID, visibility, title string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	vis, vErr := validateVisibility(visibility)
	if vErr != nil {
		return nil, vErr
	}
	cleanTitle := strings.TrimSpace(title)
	if vis == "" && cleanTitle == "" {
		return nil, BadRequest("visibility or title must be provided")
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	existing, err := q.GetPageByPublicIDAndOrg(ctx, sqlc.GetPageByPublicIDAndOrgParams{
		PublicID: publicID, OrganizationID: oid,
	})
	if err != nil {
		return nil, NotFound("Page not found")
	}
	isOwner := db.UUIDString(existing.CreatedBy) == caller.UserID
	if vis != "" {
		if !auth.Can(caller.Role, auth.PermPageSetVisibility, isOwner) {
			return nil, Forbidden("Not allowed to change visibility of this page")
		}
		if pErr := s.assertPublicAllowed(ctx, q, oid, vis); pErr != nil {
			return nil, pErr
		}
	}
	uid, _ := db.ParseUUID(caller.UserID)
	updated, err := q.PatchPageMetadata(ctx, sqlc.PatchPageMetadataParams{
		PublicID:       publicID,
		OrganizationID: oid,
		Visibility:     pgText(vis),
		Title:          pgText(cleanTitle),
		UpdatedBy:      uid,
	})
	if err != nil {
		return nil, NotFound("Page not found")
	}
	if vis != "" {
		s.RecordAudit(ctx, oid, uid, caller.UserEmail, "page.visibility", "page", publicID, vis)
	}
	return map[string]any{
		"id":         updated.PublicID,
		"url":        s.PageShellURL(updated.PublicID),
		"rawUrl":     s.PageRawURL(updated.PublicID),
		"title":      textPtr(updated.Title),
		"visibility": updated.Visibility,
	}, nil
}

func (s *Service) DeletePage(ctx context.Context, caller *auth.Caller, publicID string) *Error {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	existing, err := q.GetPageByPublicIDAndOrg(ctx, sqlc.GetPageByPublicIDAndOrgParams{
		PublicID: publicID, OrganizationID: oid,
	})
	if err != nil {
		return NotFound("Page not found")
	}
	if !auth.Can(caller.Role, auth.PermPageDelete, db.UUIDString(existing.CreatedBy) == caller.UserID) {
		return Forbidden("Not allowed to delete this page")
	}
	uid, _ := db.ParseUUID(caller.UserID)
	rows, err := q.SoftDeletePage(ctx, sqlc.SoftDeletePageParams{
		PublicID: publicID, OrganizationID: oid, DeletedBy: uid,
	})
	if err != nil || rows == 0 {
		return NotFound("Page not found")
	}
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, "page.delete", "page", publicID, "")
	return nil
}

type ListPagesFilter struct {
	Cursor     string
	Query      string
	Visibility string
	Owner      string
	Sort       string
	Page       int
	Limit      int
}

func (s *Service) ListPages(ctx context.Context, caller *auth.Caller, f ListPagesFilter) (map[string]any, *Error) {
	pool, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, err := db.ParseUUID(caller.OrganizationID)
	if err != nil || !oid.Valid {
		return nil, BadRequest("No active organization")
	}
	limit := f.Limit
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	pageNum := f.Page
	if pageNum < 1 {
		pageNum = 1
	}

	where := []string{"p.organization_id = $1", "p.deleted_at IS NULL"}
	args := []any{oid}
	nextArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	if f.Visibility == "org" || f.Visibility == "public" {
		where = append(where, "p.visibility = "+nextArg(f.Visibility))
	}
	if f.Owner == "me" {
		uid, _ := db.ParseUUID(caller.UserID)
		where = append(where, "p.created_by = "+nextArg(uid))
	} else if f.Owner != "" && f.Owner != "all" {
		if uid, pErr := db.ParseUUID(f.Owner); pErr == nil && uid.Valid {
			where = append(where, "p.created_by = "+nextArg(uid))
		}
	}
	if qStr := strings.TrimSpace(f.Query); qStr != "" {
		pat := "%" + qStr + "%"
		ph := nextArg(pat)
		where = append(where, fmt.Sprintf("(coalesce(p.title, '') ILIKE %s OR p.public_id ILIKE %s)", ph, ph))
	}
	if f.Cursor != "" {
		t, err := time.Parse(time.RFC3339Nano, f.Cursor)
		if err != nil {
			return nil, BadRequest("Invalid cursor timestamp")
		}
		where = append(where, "p.updated_at < "+nextArg(t))
	}

	whereSQL := strings.Join(where, " AND ")

	var total int
	_ = pool.QueryRow(ctx, "SELECT count(*)::int FROM pages p WHERE "+whereSQL, args...).Scan(&total)

	orderBy := "p.updated_at DESC, p.id DESC"
	switch f.Sort {
	case "updated_asc":
		orderBy = "p.updated_at ASC, p.id ASC"
	case "views_desc":
		orderBy = "p.view_count DESC, p.updated_at DESC"
	case "title_asc":
		orderBy = "lower(coalesce(p.title, p.public_id)) ASC"
	}

	offset := 0
	fetchLimit := limit + 1
	if f.Cursor == "" && pageNum > 1 {
		offset = (pageNum - 1) * limit
	}

	querySQL := fmt.Sprintf(`
		SELECT p.public_id, p.title, p.visibility, p.size_bytes, p.view_count,
		       p.created_by, u.name, p.created_at, p.updated_at
		FROM pages p
		LEFT JOIN users u ON u.id = p.created_by
		WHERE %s
		ORDER BY %s
		LIMIT %d OFFSET %d
	`, whereSQL, orderBy, fetchLimit, offset)

	rows, err := pool.Query(ctx, querySQL, args...)
	if err != nil {
		return nil, Internal("failed to query pages")
	}
	defer rows.Close()

	items := make([]map[string]any, 0, limit)
	var lastUpdated time.Time
	hasMore := false
	for rows.Next() {
		var pubID, vis string
		var title, creatorName pgtype.Text
		var sizeBytes, viewCount int32
		var createdBy pgtype.UUID
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&pubID, &title, &vis, &sizeBytes, &viewCount, &createdBy, &creatorName, &createdAt, &updatedAt); err != nil {
			return nil, Internal("failed to scan page")
		}
		if len(items) == limit {
			hasMore = true
			break
		}
		lastUpdated = updatedAt
		items = append(items, map[string]any{
			"id":          pubID,
			"url":         s.PageShellURL(pubID),
			"rawUrl":      s.PageRawURL(pubID),
			"title":       textPtr(title),
			"visibility":  vis,
			"sizeBytes":   sizeBytes,
			"viewCount":   viewCount,
			"createdBy":   db.UUIDString(createdBy),
			"creatorName": textPtr(creatorName),
			"createdAt":   createdAt,
			"updatedAt":   updatedAt,
		})
	}

	var nextCursor any
	if hasMore && !lastUpdated.IsZero() {
		nextCursor = lastUpdated.UTC().Format(time.RFC3339Nano)
	}
	summary, _ := q.GetPagesWorkspaceSummary(ctx, oid)
	return map[string]any{
		"pages":      items,
		"nextCursor": nextCursor,
		"total":      total,
		"summary": map[string]any{
			"total":       summary.Total,
			"publicCount": summary.PublicCount,
			"orgCount":    summary.OrgCount,
			"totalViews":  summary.TotalViews,
		},
	}, nil
}

type PageViewData struct {
	ID         string           `json:"id"`
	Title      string           `json:"title"`
	Visibility string           `json:"visibility"`
	SrcURL     string           `json:"srcUrl"`
	RawURL     string           `json:"rawUrl"`
	BrandName  string           `json:"brandName"`
	ThemeColor string           `json:"themeColor"`
	Watermark  WatermarkDisplay `json:"watermark"`
}

func (s *Service) GetPageView(ctx context.Context, rawSessionToken, publicID string) (*PageViewData, *Error) {
	_, q, cfg, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	page, err := q.GetPublicServingPage(ctx, publicID)
	if err != nil {
		return nil, NotFound("Page not found")
	}
	org, err := q.GetOrganizationByID(ctx, page.OrganizationID)
	if err != nil {
		return nil, NotFound("Organization not found")
	}
	st := s.loadEffectiveOrgSettings(ctx, q, page.OrganizationID)

	rawURL := s.PageRawURL(publicID)
	viewerID := ""
	viewerEmail := ""

	if page.Visibility != "public" {
		caller, cErr := s.ResolveSessionCaller(ctx, rawSessionToken)
		if cErr != nil {
			return nil, cErr
		}
		uid, _ := db.ParseUUID(caller.UserID)
		if _, mErr := q.GetOrgMemberByUser(ctx, sqlc.GetOrgMemberByUserParams{
			OrganizationID: page.OrganizationID, UserID: uid,
		}); mErr != nil {
			return nil, Forbidden("You do not have access to this page")
		}
		viewerID = caller.UserID
		viewerEmail = caller.UserEmail
	}
	k := auth.SignServeToken(cfg.AuthSecret, db.UUIDString(page.OrganizationID), publicID, viewerID, viewerEmail, 60*time.Second)
	srcURL := rawURL + "?k=" + url.QueryEscape(k)

	themeColor := "#c96442"
	if st.ThemeColor.Valid && st.ThemeColor.String != "" {
		themeColor = st.ThemeColor.String
	}
	title := publicID
	if page.Title.Valid && page.Title.String != "" {
		title = page.Title.String
	}
	wm := ResolveWatermark(WatermarkInput{
		Mode:          st.WatermarkMode,
		Scope:         st.WatermarkScope,
		Text:          textVal(st.ExportWatermark),
		OrgName:       org.Name,
		IncludeViewer: st.WatermarkIncludeViewer,
		OpacityPct:    int(st.WatermarkOpacity),
		Visibility:    page.Visibility,
		ViewerEmail:   viewerEmail,
	})
	return &PageViewData{
		ID:         publicID,
		Title:      title,
		Visibility: page.Visibility,
		SrcURL:     srcURL,
		RawURL:     rawURL,
		BrandName:  org.Name,
		ThemeColor: themeColor,
		Watermark:  wm,
	}, nil
}

type RawServedPage struct {
	ID                     pgtype.UUID
	OrganizationID         string
	OrgName                string
	Visibility             string
	ContentHash            string
	ContentID              pgtype.UUID
	WatermarkMode          string
	WatermarkScope         string
	ExportWatermark        string
	WatermarkIncludeViewer bool
	WatermarkOpacity       int
}

func (s *Service) LookupServingPage(ctx context.Context, publicID string) (*RawServedPage, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	p, err := q.GetPublicServingPage(ctx, publicID)
	if err != nil {
		return nil, NotFound("Page not found")
	}
	orgName := "Kiosk"
	if org, oErr := q.GetOrganizationByID(ctx, p.OrganizationID); oErr == nil && strings.TrimSpace(org.Name) != "" {
		orgName = org.Name
	}
	st := s.loadEffectiveOrgSettings(ctx, q, p.OrganizationID)
	return &RawServedPage{
		ID:                     p.ID,
		OrganizationID:         db.UUIDString(p.OrganizationID),
		OrgName:                orgName,
		Visibility:             p.Visibility,
		ContentHash:            textVal(p.ContentHash),
		ContentID:              p.CurrentContentID,
		WatermarkMode:          st.WatermarkMode,
		WatermarkScope:         st.WatermarkScope,
		ExportWatermark:        textVal(st.ExportWatermark),
		WatermarkIncludeViewer: st.WatermarkIncludeViewer,
		WatermarkOpacity:       int(st.WatermarkOpacity),
	}, nil
}

func (s *Service) IncrementViews(ctx context.Context, pageID pgtype.UUID) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return
	}
	_ = q.IncrementPageViewCount(ctx, pageID)
}

func (s *Service) IsMemberOfOrg(ctx context.Context, userID, orgID string) bool {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return false
	}
	uid, uErr := db.ParseUUID(userID)
	oid, oErr := db.ParseUUID(orgID)
	if uErr != nil || oErr != nil || !uid.Valid || !oid.Valid {
		return false
	}
	_, err := q.GetOrgMemberByUser(ctx, sqlc.GetOrgMemberByUserParams{OrganizationID: oid, UserID: uid})
	return err == nil
}

func (s *Service) ListPageVersions(ctx context.Context, caller *auth.Caller, publicID string) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	page, err := q.GetPageByPublicIDAndOrg(ctx, sqlc.GetPageByPublicIDAndOrgParams{
		PublicID: publicID, OrganizationID: oid,
	})
	if err != nil {
		return nil, NotFound("Page not found")
	}
	rows, err := q.ListPageVersions(ctx, page.ID)
	if err != nil {
		return nil, Internal("failed to list versions")
	}
	out := make([]map[string]any, 0, len(rows))
	for i, r := range rows {
		var editor any
		if r.EditorEmail.Valid {
			editor = r.EditorEmail.String
		} else if r.EditorName.Valid {
			editor = r.EditorName.String
		}
		out = append(out, map[string]any{
			"id":        db.UUIDString(r.ID),
			"title":     textPtr(r.Title),
			"editor":    editor,
			"createdAt": r.CreatedAt,
			"current":   i == 0,
		})
	}
	return out, nil
}

func (s *Service) RestorePageVersion(ctx context.Context, caller *auth.Caller, publicID, versionID string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	page, err := q.GetPageByPublicIDAndOrg(ctx, sqlc.GetPageByPublicIDAndOrgParams{
		PublicID: publicID, OrganizationID: oid,
	})
	if err != nil {
		return nil, NotFound("Page not found")
	}
	vid, err := db.ParseUUID(versionID)
	if err != nil || !vid.Valid {
		return nil, BadRequest("Invalid versionId")
	}
	ver, err := q.GetPageVersionByID(ctx, sqlc.GetPageVersionByIDParams{ID: vid, PageID: page.ID})
	if err != nil {
		return nil, NotFound("Version not found")
	}
	htmlContent, cErr := s.GetHTMLContent(ctx, ver.ContentID)
	if cErr != nil {
		return nil, cErr
	}
	return s.UpdatePage(ctx, caller, publicID, []byte(htmlContent), textVal(ver.Title), "")
}

func (s *Service) ExportPage(ctx context.Context, caller *auth.Caller, publicID, format string) (*ExportPayload, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	page, err := q.GetPageByPublicIDAndOrg(ctx, sqlc.GetPageByPublicIDAndOrgParams{
		PublicID: publicID, OrganizationID: oid,
	})
	if err != nil {
		return nil, NotFound("Page not found")
	}
	st := s.loadEffectiveOrgSettings(ctx, q, oid)
	if !st.AllowMemberExport && caller.Role == auth.RoleMember {
		return nil, Forbidden("Exports are restricted to organization owners and admins")
	}
	org, err := q.GetOrganizationByID(ctx, oid)
	if err != nil {
		return nil, NotFound("Organization not found")
	}
	htmlContent, cErr := s.GetHTMLContent(ctx, page.CurrentContentID)
	if cErr != nil {
		return nil, cErr
	}
	wm := ResolveWatermark(WatermarkInput{
		Mode:          st.WatermarkMode,
		Scope:         st.WatermarkScope,
		Text:          textVal(st.ExportWatermark),
		OrgName:       org.Name,
		IncludeViewer: st.WatermarkIncludeViewer,
		OpacityPct:    int(st.WatermarkOpacity),
		Visibility:    page.Visibility,
		ViewerEmail:   caller.UserEmail,
	})
	res, rErr := RenderExportPayload(ctx, s.Renderer(), page.PublicID, textVal(page.Title), htmlContent, format, wm)
	if rErr != nil {
		if domErr, ok := rErr.(*Error); ok {
			return nil, domErr
		}
		return nil, Internal(rErr.Error())
	}
	uid, _ := db.ParseUUID(caller.UserID)
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, "page.export", "page", publicID, format)
	return res, nil
}

// Templates

type StarterTemplate struct {
	Slug             string
	Name             string
	Category         string
	Description      string
	PromptGuidelines string
}

var StarterTemplates = []StarterTemplate{
	{
		Slug:        "exec-report",
		Name:        "Executive Report",
		Category:    "report",
		Description: "Editorial executive summary report layout and visual system",
		PromptGuidelines: `# Executive Report Style Guide

## Palette & Tokens
- Background: ` + "`#faf9f5`" + ` (warm paper) with ` + "`#ffffff`" + ` elevated cards and ` + "`#ded9ce`" + ` 1px hairline borders.
- Ink: ` + "`#141413`" + ` primary text, ` + "`#5e5d59`" + ` secondary text, ` + "`#87867f`" + ` muted captions.
- Accent: ` + "`#c96442`" + ` terracotta for key callouts and primary chart series; ` + "`#2f6f4e`" + ` positive, ` + "`#b45309`" + ` warning.

## Typography & Layout
- Headings: serif display (` + "`Newsreader, Georgia, 'Songti SC', serif`" + `), tight tracking, clear hierarchy.
- Body & UI: sans-serif (` + "`'Plus Jakarta Sans', Inter, system-ui, 'PingFang SC', sans-serif`" + `), 16px base, ` + "`line-height: 1.6`" + `, tabular numerals (` + "`font-variant-numeric: tabular-nums`" + `).
- Single centered reading column (` + "`max-width: 860px`" + `), generous vertical rhythm (` + "`padding: 40px 24px`" + `).

## Structure & Constraints
- Lead with a crisp title block, date/author metadata, and a 3–4 card KPI summary row before narrative sections.
- Use concise bulleted takeaways, clean tables with subtle row dividers, and inline SVG charts where helpful.
- Must be 100% self-contained HTML (inline CSS/JS/SVG only; no external network fonts, scripts, or images).`,
	},
	{
		Slug:        "kpi-dashboard",
		Name:        "KPI Dashboard",
		Category:    "dashboard",
		Description: "Responsive metric grid and data visualization style guide",
		PromptGuidelines: `# KPI Dashboard Style Guide

## Palette & Tokens
- Canvas: ` + "`#f8fafc`" + ` cool neutral surface, ` + "`#ffffff`" + ` cards with ` + "`1px solid #e2e8f0`" + ` border and ` + "`12px`" + ` radius.
- Ink: ` + "`#0f172a`" + ` primary, ` + "`#475569`" + ` labels, ` + "`#94a3b8`" + ` gridlines.
- Series colors: ` + "`#2563eb`" + ` primary, ` + "`#0d9488`" + ` secondary, ` + "`#f59e0b`" + ` tertiary, ` + "`#dc2626`" + ` alert.

## Layout & Components
- Responsive CSS Grid (` + "`max-width: 1200px`" + `, ` + "`gap: 16px`" + `) with a 4-column top KPI strip collapsing gracefully on mobile.
- Each KPI card shows metric label, large tabular value, and delta badge (percentage + directional indicator).
- Render charts as crisp, responsive inline SVGs with clear axis labels, legends, and hover tooltips where appropriate.

## Constraints
- Keep density balanced: avoid wall-of-text paragraphs inside dashboard cards.
- Must be 100% self-contained HTML (inline CSS/JS/SVG only; no external CDN assets or fetch calls).`,
	},
}

var tplSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func isValidTemplateCategory(c string) bool {
	switch c {
	case "report", "proposal", "dashboard", "doc", "deck", "custom":
		return true
	default:
		return false
	}
}

func (s *Service) ListTemplates(ctx context.Context, caller *auth.Caller, category string) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	rows, err := q.ListOrgTemplates(ctx, sqlc.ListOrgTemplatesParams{
		OrganizationID: oid,
		Category:       pgText(strings.TrimSpace(category)),
	})
	if err != nil {
		return nil, Internal("failed to list templates")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"id":               db.UUIDString(r.ID),
			"slug":             r.Slug,
			"name":             r.Name,
			"category":         r.Category,
			"description":      textPtr(r.Description),
			"promptGuidelines": textPtr(r.PromptGuidelines),
			"version":          r.CurrentVersion,
			"isDefault":        r.IsDefault,
			"updatedAt":        r.UpdatedAt,
		})
	}
	return out, nil
}

func (s *Service) GetTemplate(ctx context.Context, caller *auth.Caller, slug string, version *int) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	tpl, err := q.GetOrgTemplateBySlug(ctx, sqlc.GetOrgTemplateBySlugParams{OrganizationID: oid, Slug: slug})
	if err != nil {
		return nil, NotFound("Template not found")
	}
	verNum := tpl.CurrentVersion
	guidelines := tpl.PromptGuidelines
	if version != nil {
		vRow, vErr := q.GetOrgTemplateVersion(ctx, sqlc.GetOrgTemplateVersionParams{
			TemplateID: tpl.ID, VersionNumber: int32(*version),
		})
		if vErr != nil {
			return nil, NotFound("Template version not found")
		}
		verNum = vRow.VersionNumber
		guidelines = vRow.PromptGuidelines
	}
	return map[string]any{
		"id":               db.UUIDString(tpl.ID),
		"slug":             tpl.Slug,
		"name":             tpl.Name,
		"category":         tpl.Category,
		"description":      textPtr(tpl.Description),
		"promptGuidelines": textVal(guidelines),
		"version":          verNum,
		"isDefault":        tpl.IsDefault,
		"updatedAt":        tpl.UpdatedAt,
	}, nil
}

type TemplateInput struct {
	Slug             string
	Name             string
	Category         string
	Description      string
	PromptGuidelines string
	IsDefault        bool
	ChangeNote       string
}

func (s *Service) CreateTemplate(ctx context.Context, caller *auth.Caller, in TemplateInput) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	if !auth.Can(caller.Role, auth.PermOrgUpdate, false) {
		return nil, Forbidden("Insufficient permissions")
	}
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	if !tplSlugRe.MatchString(slug) || strings.TrimSpace(in.Name) == "" || !isValidTemplateCategory(in.Category) || strings.TrimSpace(in.PromptGuidelines) == "" {
		return nil, BadRequest("Valid slug, name, category, and promptGuidelines are required")
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	uid, _ := db.ParseUUID(caller.UserID)
	tpl, err := q.CreateOrgTemplate(ctx, sqlc.CreateOrgTemplateParams{
		ID:               db.NewPGUUIDv7(),
		OrganizationID:   oid,
		Slug:             slug,
		Name:             strings.TrimSpace(in.Name),
		Category:         in.Category,
		Description:      pgText(in.Description),
		PromptGuidelines: pgText(in.PromptGuidelines),
		CurrentContentID: pgtype.UUID{},
		IsDefault:        in.IsDefault,
		CreatedBy:        uid,
	})
	if err != nil {
		return nil, Conflict("slug_taken", "Template slug already exists")
	}
	_, _ = q.CreateOrgTemplateVersion(ctx, sqlc.CreateOrgTemplateVersionParams{
		ID:               db.NewPGUUIDv7(),
		TemplateID:       tpl.ID,
		VersionNumber:    1,
		ContentID:        pgtype.UUID{},
		PromptGuidelines: tpl.PromptGuidelines,
		ChangeNote:       pgText(in.ChangeNote),
		CreatedBy:        uid,
	})
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, "template.create", "template", slug, tpl.Name)
	return s.GetTemplate(ctx, caller, slug, nil)
}

func (s *Service) UpdateTemplate(ctx context.Context, caller *auth.Caller, slug string, in TemplateInput) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	if !auth.Can(caller.Role, auth.PermOrgUpdate, false) {
		return nil, Forbidden("Insufficient permissions")
	}
	if strings.TrimSpace(in.Name) == "" || !isValidTemplateCategory(in.Category) || strings.TrimSpace(in.PromptGuidelines) == "" {
		return nil, BadRequest("Valid name, category, and promptGuidelines are required")
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	uid, _ := db.ParseUUID(caller.UserID)
	updated, err := q.UpdateOrgTemplate(ctx, sqlc.UpdateOrgTemplateParams{
		OrganizationID:   oid,
		Slug:             slug,
		Name:             strings.TrimSpace(in.Name),
		Category:         in.Category,
		Description:      pgText(in.Description),
		PromptGuidelines: pgText(in.PromptGuidelines),
		CurrentContentID: pgtype.UUID{},
		IsDefault:        in.IsDefault,
		UpdatedBy:        uid,
	})
	if err != nil {
		return nil, NotFound("Template not found")
	}
	_, _ = q.CreateOrgTemplateVersion(ctx, sqlc.CreateOrgTemplateVersionParams{
		ID:               db.NewPGUUIDv7(),
		TemplateID:       updated.ID,
		VersionNumber:    updated.CurrentVersion,
		ContentID:        pgtype.UUID{},
		PromptGuidelines: updated.PromptGuidelines,
		ChangeNote:       pgText(in.ChangeNote),
		CreatedBy:        uid,
	})
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, "template.update", "template", slug, updated.Name)
	return s.GetTemplate(ctx, caller, slug, nil)
}

func (s *Service) DeleteTemplate(ctx context.Context, caller *auth.Caller, slug string) *Error {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return errDB
	}
	if !auth.Can(caller.Role, auth.PermOrgUpdate, false) {
		return Forbidden("Insufficient permissions")
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	rows, err := q.SoftDeleteOrgTemplate(ctx, sqlc.SoftDeleteOrgTemplateParams{OrganizationID: oid, Slug: slug})
	if err != nil || rows == 0 {
		return NotFound("Template not found")
	}
	uid, _ := db.ParseUUID(caller.UserID)
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, "template.delete", "template", slug, "")
	return nil
}

func (s *Service) ListTemplateVersions(ctx context.Context, caller *auth.Caller, slug string) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	tpl, err := q.GetOrgTemplateBySlug(ctx, sqlc.GetOrgTemplateBySlugParams{OrganizationID: oid, Slug: slug})
	if err != nil {
		return nil, NotFound("Template not found")
	}
	rows, _ := q.ListOrgTemplateVersions(ctx, tpl.ID)
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"versionNumber": r.VersionNumber,
			"changeNote":    textPtr(r.ChangeNote),
			"createdAt":     r.CreatedAt,
		})
	}
	return out, nil
}

func (s *Service) RestoreTemplateVersion(ctx context.Context, caller *auth.Caller, slug string, verNum int) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	tpl, err := q.GetOrgTemplateBySlug(ctx, sqlc.GetOrgTemplateBySlugParams{OrganizationID: oid, Slug: slug})
	if err != nil {
		return nil, NotFound("Template not found")
	}
	ver, err := q.GetOrgTemplateVersion(ctx, sqlc.GetOrgTemplateVersionParams{
		TemplateID: tpl.ID, VersionNumber: int32(verNum),
	})
	if err != nil {
		return nil, NotFound("Template version not found")
	}
	return s.UpdateTemplate(ctx, caller, slug, TemplateInput{
		Name:             tpl.Name,
		Category:         tpl.Category,
		Description:      textVal(tpl.Description),
		PromptGuidelines: textVal(ver.PromptGuidelines),
		IsDefault:        tpl.IsDefault,
		ChangeNote:       fmt.Sprintf("Restored from v%d", verNum),
	})
}

func (s *Service) ImportStarters(ctx context.Context, caller *auth.Caller) (int, *Error) {
	if !auth.Can(caller.Role, auth.PermOrgUpdate, false) {
		return 0, Forbidden("Insufficient permissions")
	}
	existing, err := s.ListTemplates(ctx, caller, "")
	if err != nil {
		return 0, err
	}
	have := make(map[string]bool, len(existing))
	for _, item := range existing {
		if sl, ok := item["slug"].(string); ok {
			have[sl] = true
		}
	}
	imported := 0
	for _, st := range StarterTemplates {
		if have[st.Slug] {
			continue
		}
		if _, cErr := s.CreateTemplate(ctx, caller, TemplateInput{
			Slug:             st.Slug,
			Name:             st.Name,
			Category:         st.Category,
			Description:      st.Description,
			PromptGuidelines: st.PromptGuidelines,
			IsDefault:        false,
			ChangeNote:       "Imported built-in starter style guide",
		}); cErr == nil {
			imported++
		}
	}
	return imported, nil
}

// Abuse Reports & System Admin

var pubIDFromURLRe = regexp.MustCompile(`(?:/p/|/v/|^)([0-9A-Za-z]{12})(?:[/?#]|$)`)

func (s *Service) SubmitAbuseReport(ctx context.Context, pageURL, reason, category, clientIP string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	cleanURL := strings.TrimSpace(pageURL)
	cleanReason := strings.TrimSpace(reason)
	if cleanURL == "" || cleanReason == "" {
		return nil, BadRequest("pageUrl and reason are required")
	}
	if category == "" {
		category = "phishing"
	}
	var pubID string
	var linkedPageID pgtype.UUID
	if m := pubIDFromURLRe.FindStringSubmatch(cleanURL); len(m) == 2 {
		pubID = m[1]
		if p, pErr := q.GetPublicServingPage(ctx, pubID); pErr == nil {
			linkedPageID = p.ID
		}
	}
	row, err := q.CreateAbuseReport(ctx, sqlc.CreateAbuseReportParams{
		ID:             db.NewPGUUIDv7(),
		PageID:         linkedPageID,
		PublicID:       pgText(pubID),
		PageUrl:        cleanURL,
		Category:       category,
		Details:        cleanReason,
		ReporterIpHash: pgText(protection.HashReporterIP(clientIP)),
	})
	if err != nil {
		return nil, Internal("failed to record abuse report")
	}
	return map[string]any{"id": db.UUIDString(row.ID), "status": row.Status}, nil
}

func (s *Service) AdminReadiness(ctx context.Context) (int, map[string]any) {
	pool, _, _, errDB := s.dbState()
	deps := map[string]any{}
	overall := "ok"

	t0 := time.Now()
	if errDB != nil || pool.Ping(ctx) != nil {
		deps["database"] = map[string]any{"status": "unavailable", "latencyMs": time.Since(t0).Milliseconds(), "errorCode": "db_unavailable"}
		overall = "unavailable"
	} else {
		deps["database"] = map[string]any{"status": "ok", "latencyMs": time.Since(t0).Milliseconds()}
	}

	t1 := time.Now()
	if prof, err := s.EnsureDefaultLocalStorageProfile(ctx); err == nil {
		if store, sErr := s.openStoreForProfile(prof); sErr == nil && store.Ping(ctx) == nil {
			deps["storage"] = map[string]any{"status": "ok", "latencyMs": time.Since(t1).Milliseconds()}
		} else {
			deps["storage"] = map[string]any{"status": "unavailable", "latencyMs": time.Since(t1).Milliseconds(), "errorCode": "storage_unavailable"}
			overall = "unavailable"
		}
	}

	rc := s.Renderer()
	if !rc.Enabled() {
		deps["render"] = map[string]any{"status": "disabled", "latencyMs": 0}
	} else {
		t2 := time.Now()
		if err := rc.Ping(ctx); err != nil {
			deps["render"] = map[string]any{"status": "degraded", "latencyMs": time.Since(t2).Milliseconds(), "errorCode": "render_unavailable"}
			if overall == "ok" {
				overall = "degraded"
			}
		} else {
			deps["render"] = map[string]any{"status": "ok", "latencyMs": time.Since(t2).Milliseconds()}
		}
	}

	code := 200
	if overall == "unavailable" {
		code = 503
	}
	return code, map[string]any{"status": overall, "dependencies": deps}
}

func (s *Service) AdminUnpublish(ctx context.Context, publicID, reason string) (bool, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return false, errDB
	}
	if strings.TrimSpace(publicID) == "" {
		return false, BadRequest("Missing publicId")
	}
	if reason == "" {
		reason = "admin_takedown"
	}
	rows, err := q.AdminBlockPage(ctx, sqlc.AdminBlockPageParams{
		PublicID:      strings.TrimSpace(publicID),
		BlockedReason: pgText(reason),
	})
	if err != nil {
		return false, Internal("failed to unpublish page")
	}
	return rows > 0, nil
}

func (s *Service) AdminListInactivePages(ctx context.Context, query string, limit int) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := q.AdminListInactivePages(ctx, sqlc.AdminListInactivePagesParams{
		Limit: int32(limit),
		Query: pgText(strings.TrimSpace(query)),
	})
	if err != nil {
		return nil, Internal("failed to list deleted or blocked pages")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		state := "deleted"
		if r.DeletedAt == nil && r.BlockedAt != nil {
			state = "blocked"
		}
		out = append(out, map[string]any{
			"publicId":         r.PublicID,
			"title":            textPtr(r.Title),
			"organizationId":   db.UUIDString(r.OrganizationID),
			"organizationName": r.OrganizationName,
			"visibility":       r.Visibility,
			"sizeBytes":        r.SizeBytes,
			"state":            state,
			"deletedAt":        r.DeletedAt,
			"deletedByEmail":   textPtr(r.DeletedByEmail),
			"blockedAt":        r.BlockedAt,
			"blockedReason":    textPtr(r.BlockedReason),
			"updatedAt":        r.UpdatedAt,
		})
	}
	return out, nil
}

func (s *Service) AdminRestorePage(ctx context.Context, caller *auth.Caller, publicID string) (bool, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return false, errDB
	}
	cleanID := strings.TrimSpace(publicID)
	if cleanID == "" {
		return false, BadRequest("Missing publicId")
	}
	uid, _ := db.ParseUUID(caller.UserID)
	restored, err := q.AdminRestorePage(ctx, sqlc.AdminRestorePageParams{
		PublicID:  cleanID,
		UpdatedBy: uid,
	})
	if err != nil {
		return false, NotFound("Deleted or blocked page not found")
	}
	s.RecordAudit(ctx, restored.OrganizationID, uid, caller.UserEmail, "page.restore", "page", cleanID, "Restored by system admin")
	return true, nil
}

func (s *Service) AdminListReports(ctx context.Context, status string, limit int) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := q.ListAbuseReports(ctx, sqlc.ListAbuseReportsParams{
		Status: pgText(strings.TrimSpace(status)),
		Limit:  int32(limit),
	})
	if err != nil {
		return nil, Internal("failed to list abuse reports")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, formatAbuseReport(r))
	}
	return out, nil
}

func (s *Service) AdminUpdateReport(ctx context.Context, idStr, status string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	if status != "pending" && status != "reviewed" && status != "resolved" && status != "dismissed" {
		return nil, BadRequest("invalid report status")
	}
	id, err := db.ParseUUID(idStr)
	if err != nil || !id.Valid {
		return nil, BadRequest("invalid report id")
	}
	r, err := q.UpdateAbuseReportStatus(ctx, sqlc.UpdateAbuseReportStatusParams{ID: id, Status: status})
	if err != nil {
		return nil, NotFound("Report not found")
	}
	return formatAbuseReport(r), nil
}

func formatAbuseReport(r sqlc.AbuseReport) map[string]any {
	var pageID any
	if r.PageID.Valid {
		pageID = db.UUIDString(r.PageID)
	}
	return map[string]any{
		"id":        db.UUIDString(r.ID),
		"pageId":    pageID,
		"publicId":  textPtr(r.PublicID),
		"pageUrl":   r.PageUrl,
		"category":  r.Category,
		"details":   r.Details,
		"status":    r.Status,
		"createdAt": r.CreatedAt,
	}
}

func formatStorageProfileWithUsage(p sqlc.StorageProfile, objectCount int32, storedBytes int64) map[string]any {
	cfgMap := map[string]any{}
	if len(p.Config) > 0 {
		_ = json.Unmarshal(p.Config, &cfgMap)
	}
	return map[string]any{
		"id":            db.UUIDString(p.ID),
		"name":          p.Name,
		"provider":      p.Provider,
		"config":        cfgMap,
		"enabled":       p.Enabled,
		"isDefault":     p.IsDefault,
		"status":        p.Status,
		"lastCheckedAt": p.LastCheckedAt,
		"lastErrorCode": textPtr(p.LastErrorCode),
		"objectCount":   objectCount,
		"storedBytes":   storedBytes,
		"createdAt":     p.CreatedAt,
		"updatedAt":     p.UpdatedAt,
	}
}

func formatStorageProfile(p sqlc.StorageProfile) map[string]any {
	return formatStorageProfileWithUsage(p, 0, 0)
}

func (s *Service) AdminListStorageProfiles(ctx context.Context) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	_, _ = s.EnsureDefaultLocalStorageProfile(ctx)
	rows, err := q.ListStorageProfiles(ctx)
	if err != nil {
		return nil, Internal("failed to list storage profiles")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		usage, _ := q.GetStorageProfileUsage(ctx, r.ID)
		out = append(out, formatStorageProfileWithUsage(r, usage.ObjectCount, usage.StoredBytes))
	}
	return out, nil
}

func (s *Service) AdminCreateStorageProfile(ctx context.Context, actorUID pgtype.UUID, name, provider string, cfgMap, credsMap map[string]any) (map[string]any, *Error) {
	_, q, cfg, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	if strings.TrimSpace(name) == "" {
		return nil, BadRequest("Profile name is required")
	}
	if _, err := storage.NewStoreFromProfile(provider, cfgMap, credsMap); err != nil {
		return nil, BadRequest(err.Error())
	}
	rawCfg, _ := json.Marshal(cfgMap)
	sealed, err := storage.SealCredentials(cfg.StorageSecret, credsMap)
	if err != nil {
		return nil, Internal("failed to encrypt credentials")
	}
	row, err := q.CreateStorageProfile(ctx, sqlc.CreateStorageProfileParams{
		ID:                    db.NewPGUUIDv7(),
		Name:                  strings.TrimSpace(name),
		Provider:              provider,
		Config:                rawCfg,
		CredentialsCiphertext: sealed.Ciphertext,
		CredentialsIv:         sealed.IV,
		CredentialsTag:        sealed.Tag,
		CredentialKeyVersion:  sealed.KeyVersion,
		Status:                "unverified",
		CreatedBy:             actorUID,
	})
	if err != nil {
		return nil, Conflict("name_taken", "Storage profile name already exists")
	}
	return formatStorageProfile(row), nil
}

func (s *Service) AdminUpdateStorageProfile(ctx context.Context, actorUID pgtype.UUID, idStr, name string, cfgMap, credsMap map[string]any) (map[string]any, *Error) {
	_, q, cfg, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	pid, err := db.ParseUUID(idStr)
	if err != nil || !pid.Valid {
		return nil, BadRequest("invalid profile id")
	}
	existing, err := q.GetStorageProfileByID(ctx, pid)
	if err != nil {
		return nil, NotFound("Storage profile not found")
	}
	if strings.TrimSpace(name) == "" {
		name = existing.Name
	}
	rawCfg := existing.Config
	mergedCfg := map[string]any{}
	if len(existing.Config) > 0 {
		_ = json.Unmarshal(existing.Config, &mergedCfg)
	}
	if cfgMap != nil {
		mergedCfg = cfgMap
		rawCfg, _ = json.Marshal(cfgMap)
	}
	mergedCreds, _ := storage.OpenCredentials(cfg.StorageSecret, storage.SealedCredentials{
		Ciphertext: existing.CredentialsCiphertext,
		IV:         existing.CredentialsIv,
		Tag:        existing.CredentialsTag,
		KeyVersion: existing.CredentialKeyVersion,
	})
	if mergedCreds == nil {
		mergedCreds = map[string]any{}
	}
	ct, iv, tag := existing.CredentialsCiphertext, existing.CredentialsIv, existing.CredentialsTag
	if len(credsMap) > 0 {
		for k, v := range credsMap {
			if sv, ok := v.(string); ok && strings.TrimSpace(sv) == "" {
				continue
			}
			mergedCreds[k] = v
		}
		sealed, sErr := storage.SealCredentials(cfg.StorageSecret, mergedCreds)
		if sErr != nil {
			return nil, Internal("failed to encrypt credentials")
		}
		ct, iv, tag = sealed.Ciphertext, sealed.IV, sealed.Tag
	}
	if _, err := storage.NewStoreFromProfile(existing.Provider, mergedCfg, mergedCreds); err != nil {
		return nil, BadRequest(err.Error())
	}
	updated, err := q.UpdateStorageProfile(ctx, sqlc.UpdateStorageProfileParams{
		ID:                    pid,
		Name:                  strings.TrimSpace(name),
		Config:                rawCfg,
		CredentialsCiphertext: ct,
		CredentialsIv:         iv,
		CredentialsTag:        tag,
		UpdatedBy:             actorUID,
	})
	if err != nil {
		return nil, Internal("failed to update storage profile")
	}
	return formatStorageProfile(updated), nil
}

func (s *Service) AdminDeleteStorageProfile(ctx context.Context, idStr string) *Error {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return errDB
	}
	pid, err := db.ParseUUID(idStr)
	if err != nil || !pid.Valid {
		return BadRequest("invalid profile id")
	}
	refs, _ := q.CountStorageProfileReferences(ctx, pid)
	if refs > 0 {
		return Conflict("profile_in_use", "Storage profile still holds referenced content")
	}
	rows, err := q.DeleteStorageProfile(ctx, pid)
	if err != nil || rows == 0 {
		return Conflict("cannot_delete_default", "Cannot delete default or nonexistent storage profile")
	}
	return nil
}

func (s *Service) AdminTestStorageProfile(ctx context.Context, idStr string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	pid, err := db.ParseUUID(idStr)
	if err != nil || !pid.Valid {
		return nil, BadRequest("invalid profile id")
	}
	prof, err := q.GetStorageProfileByID(ctx, pid)
	if err != nil {
		return nil, NotFound("Storage profile not found")
	}
	store, err := s.openStoreForProfile(prof)
	status := "healthy"
	errCode := ""
	if err != nil || store.Ping(ctx) != nil {
		status = "error"
		errCode = "probe_failed"
	}
	updated, _ := q.RecordStorageProfileHealth(ctx, sqlc.RecordStorageProfileHealthParams{
		ID:            pid,
		Status:        status,
		LastErrorCode: pgText(errCode),
	})
	if status != "healthy" {
		return nil, BadRequest("Storage connectivity probe failed")
	}
	return formatStorageProfile(updated), nil
}

func (s *Service) AdminSetStorageProfileEnabled(ctx context.Context, actorUID pgtype.UUID, idStr string, enabled bool) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	pid, err := db.ParseUUID(idStr)
	if err != nil || !pid.Valid {
		return nil, BadRequest("invalid profile id")
	}
	prof, err := q.GetStorageProfileByID(ctx, pid)
	if err != nil {
		return nil, NotFound("Storage profile not found")
	}
	if !enabled && prof.IsDefault {
		return nil, BadRequest("Cannot disable the active default storage profile")
	}
	updated, err := q.SetStorageProfileEnabled(ctx, sqlc.SetStorageProfileEnabledParams{
		ID: pid, Enabled: enabled, UpdatedBy: actorUID,
	})
	if err != nil {
		return nil, Internal("failed to update storage profile")
	}
	return formatStorageProfile(updated), nil
}

func (s *Service) AdminSetDefaultStorageProfile(ctx context.Context, actorUID pgtype.UUID, idStr string) (map[string]any, *Error) {
	pool, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	pid, err := db.ParseUUID(idStr)
	if err != nil || !pid.Valid {
		return nil, BadRequest("invalid profile id")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, Internal("failed to start transaction")
	}
	defer tx.Rollback(ctx)
	qtx := q.WithTx(tx)
	if err := qtx.ClearDefaultStorageProfiles(ctx); err != nil {
		return nil, Internal("failed to clear previous default profile")
	}
	updated, err := qtx.PromoteDefaultStorageProfile(ctx, sqlc.PromoteDefaultStorageProfileParams{
		ID: pid, UpdatedBy: actorUID,
	})
	if err != nil {
		return nil, NotFound("Storage profile not found")
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, Internal("failed to commit default profile")
	}
	return formatStorageProfile(updated), nil
}

func formatMigration(m sqlc.StorageMigration) map[string]any {
	var srcID, dstID any
	if m.SourceProfileID.Valid {
		srcID = db.UUIDString(m.SourceProfileID)
	}
	if m.TargetProfileID.Valid {
		dstID = db.UUIDString(m.TargetProfileID)
	}
	return map[string]any{
		"id":              db.UUIDString(m.ID),
		"kind":            m.Kind,
		"status":          m.Status,
		"sourceProfileId": srcID,
		"targetProfileId": dstID,
		"processedCount":  m.ProcessedCount,
		"migratedCount":   m.MigratedCount,
		"failedCount":     m.FailedCount,
		"totalBytes":      m.TotalBytes,
		"lastErrorCode":   textPtr(m.LastErrorCode),
		"createdAt":       m.CreatedAt,
		"startedAt":       m.StartedAt,
		"updatedAt":       m.UpdatedAt,
		"completedAt":     m.CompletedAt,
	}
}

func (s *Service) AdminListStorageMigrations(ctx context.Context) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	rows, err := q.ListStorageMigrations(ctx)
	if err != nil {
		return nil, Internal("failed to list storage migrations")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, formatMigration(r))
	}
	return out, nil
}

func (s *Service) AdminCreateStorageMigration(ctx context.Context, actorUID pgtype.UUID, kind, srcIDStr, dstIDStr string, opts map[string]any) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	switch kind {
	case "backfill", "repoint", "purge", "orphan_scan", "orphan_delete":
	default:
		return nil, BadRequest("invalid migration kind")
	}
	srcID, _ := db.ParseUUID(srcIDStr)
	dstID, _ := db.ParseUUID(dstIDStr)
	rawOpts, _ := json.Marshal(opts)
	if len(rawOpts) == 0 || string(rawOpts) == "null" {
		rawOpts = []byte("{}")
	}
	row, err := q.CreateStorageMigration(ctx, sqlc.CreateStorageMigrationParams{
		ID:              db.NewPGUUIDv7(),
		Kind:            kind,
		SourceProfileID: srcID,
		TargetProfileID: dstID,
		Options:         rawOpts,
		CreatedBy:       actorUID,
	})
	if err != nil {
		return nil, Internal("failed to create storage migration")
	}
	var processed, migrated, failed int32
	var totalBytes int64
	finalStatus := "completed"
	var lastErrCode pgtype.Text

	if (kind == "backfill" || kind == "repoint" || kind == "purge") && srcID.Valid && dstID.Valid && srcID != dstID {
		srcProf, errSrc := q.GetStorageProfileByID(ctx, srcID)
		dstProf, errDst := q.GetStorageProfileByID(ctx, dstID)
		if errSrc != nil || errDst != nil {
			return nil, BadRequest("valid sourceProfileId and targetProfileId are required")
		}
		srcStore, errSrcS := s.openStoreForProfile(srcProf)
		dstStore, errDstS := s.openStoreForProfile(dstProf)
		if errSrcS != nil || errDstS != nil {
			return nil, BadRequest("unable to initialize source or target storage backend")
		}
		items, _ := q.ListPageContentByProfile(ctx, srcID)
		for _, item := range items {
			processed++
			if kind == "purge" {
				refs, rErr := q.CountPageContentActiveReferences(ctx, item.ID)
				if rErr != nil || refs > 0 {
					continue
				}
				dstCopy, dErr := q.GetPageContentByOrgProfileHash(ctx, sqlc.GetPageContentByOrgProfileHashParams{
					OrganizationID:   item.OrganizationID,
					StorageProfileID: dstID,
					ContentHash:      item.ContentHash,
				})
				if dErr != nil {
					failed++
					lastErrCode = pgText("missing_target_replica")
					continue
				}
				if _, gErr := dstStore.Get(ctx, dstCopy.ObjectKey); gErr != nil {
					failed++
					lastErrCode = pgText("target_unverified")
					continue
				}
				_ = srcStore.Delete(ctx, item.ObjectKey)
				if delErr := q.DeletePageContentByID(ctx, item.ID); delErr != nil {
					failed++
					lastErrCode = pgText("db_delete_failed")
					continue
				}
				migrated++
				totalBytes += int64(item.SizeBytes)
				continue
			}

			data, gErr := srcStore.Get(ctx, item.ObjectKey)
			if gErr != nil {
				// Allow repoint/backfill metadata reconciliation if object was already uploaded to target
				data, gErr = dstStore.Get(ctx, item.ObjectKey)
				if gErr != nil {
					failed++
					lastErrCode = pgText("read_failed")
					continue
				}
			} else {
				if pErr := dstStore.Put(ctx, item.ObjectKey, data); pErr != nil {
					failed++
					lastErrCode = pgText("write_failed")
					continue
				}
			}

			dstContent, uErr := q.UpsertPageContent(ctx, sqlc.UpsertPageContentParams{
				ID:               db.NewPGUUIDv7(),
				OrganizationID:   item.OrganizationID,
				StorageProfileID: dstID,
				ObjectKey:        item.ObjectKey,
				ContentHash:      item.ContentHash,
				SizeBytes:        item.SizeBytes,
			})
			if uErr != nil {
				failed++
				lastErrCode = pgText("metadata_failed")
				continue
			}

			if kind == "repoint" {
				_ = q.RepointPagesCurrentContent(ctx, sqlc.RepointPagesCurrentContentParams{
					CurrentContentID:   item.ID,
					CurrentContentID_2: dstContent.ID,
				})
				_ = q.RepointPageVersionsContent(ctx, sqlc.RepointPageVersionsContentParams{
					ContentID:   item.ID,
					ContentID_2: dstContent.ID,
				})
				_ = q.RepointTemplatesCurrentContent(ctx, sqlc.RepointTemplatesCurrentContentParams{
					CurrentContentID:   item.ID,
					CurrentContentID_2: dstContent.ID,
				})
				_ = q.RepointTemplateVersionsContent(ctx, sqlc.RepointTemplateVersionsContentParams{
					ContentID:   item.ID,
					ContentID_2: dstContent.ID,
				})
			}
			migrated++
			totalBytes += int64(len(data))
		}
		if failed > 0 {
			finalStatus = "completed_with_failures"
		}
	}

	now := time.Now()
	completed, err := q.UpdateStorageMigrationProgress(ctx, sqlc.UpdateStorageMigrationProgressParams{
		ID:             row.ID,
		Status:         finalStatus,
		ProcessedCount: processed,
		MigratedCount:  migrated,
		FailedCount:    failed,
		TotalBytes:     totalBytes,
		LastErrorCode:  lastErrCode,
		CompletedAt:    &now,
	})
	if err == nil {
		row = completed
	}
	return formatMigration(row), nil
}

func (s *Service) AdminGetStorageMigration(ctx context.Context, idStr string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	mid, err := db.ParseUUID(idStr)
	if err != nil || !mid.Valid {
		return nil, BadRequest("invalid migration id")
	}
	m, err := q.GetStorageMigrationByID(ctx, mid)
	if err != nil {
		return nil, NotFound("Migration not found")
	}
	fails, _ := q.ListStorageMigrationFailures(ctx, mid)
	fOut := make([]map[string]any, 0, len(fails))
	for _, f := range fails {
		fOut = append(fOut, map[string]any{
			"id":            db.UUIDString(f.ID),
			"sourceType":    f.SourceType,
			"sourceId":      f.SourceID,
			"errorCode":     f.ErrorCode,
			"attempts":      f.Attempts,
			"lastAttemptAt": f.LastAttemptAt,
		})
	}
	return map[string]any{
		"migration": formatMigration(m),
		"failures":  fOut,
	}, nil
}
