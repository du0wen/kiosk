package client

import (
	"fmt"
	"time"
)

type APIError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Quota   string `json:"quota,omitempty"`
	Current int64  `json:"current,omitempty"`
	Limit   int64  `json:"limit,omitempty"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("kiosk api error (%d %s): %s", e.Status, e.Code, e.Message)
}

type UserSummary struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

type OrganizationRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type OrganizationSummary struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	LogoURL   *string   `json:"logoUrl,omitempty"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
}

type MeResponse struct {
	User          *UserSummary     `json:"user"`
	Organization  *OrganizationRef `json:"organization"`
	Role          string           `json:"role"`
	IsSystemAdmin bool             `json:"isSystemAdmin"`
}

type AuthSessionResponse struct {
	User                 UserSummary `json:"user"`
	ActiveOrganizationID string      `json:"activeOrganizationId"`
}

type PublishOptions struct {
	Title      string
	Visibility string
}

type PageCreateResponse struct {
	ID         string    `json:"id"`
	URL        string    `json:"url"`
	RawURL     string    `json:"rawUrl"`
	Visibility string    `json:"visibility"`
	CreatedAt  time.Time `json:"createdAt"`
}

type PageUpdateResponse struct {
	ID         string    `json:"id"`
	URL        string    `json:"url"`
	RawURL     string    `json:"rawUrl"`
	Visibility string    `json:"visibility"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type PageDetail struct {
	ID         string    `json:"id"`
	URL        string    `json:"url"`
	RawURL     string    `json:"rawUrl"`
	Title      *string   `json:"title"`
	Visibility string    `json:"visibility"`
	SizeBytes  int       `json:"sizeBytes"`
	ViewCount  int       `json:"viewCount"`
	CreatedBy  string    `json:"createdBy,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type PagePatchRequest struct {
	Visibility string `json:"visibility,omitempty"`
	Title      string `json:"title,omitempty"`
}

type PagePatchResponse struct {
	ID         string  `json:"id"`
	URL        string  `json:"url"`
	RawURL     string  `json:"rawUrl"`
	Title      *string `json:"title,omitempty"`
	Visibility string  `json:"visibility"`
}

type PagesWorkspaceSummary struct {
	Total       int `json:"total"`
	PublicCount int `json:"publicCount"`
	OrgCount    int `json:"orgCount"`
	TotalViews  int `json:"totalViews"`
}

type PageListResponse struct {
	Pages      []PageDetail           `json:"pages"`
	NextCursor *string                `json:"nextCursor"`
	Total      int                    `json:"total"`
	Summary    *PagesWorkspaceSummary `json:"summary,omitempty"`
}

type PageVersionItem struct {
	ID        string    `json:"id"`
	Title     *string   `json:"title"`
	Editor    *string   `json:"editor"`
	CreatedAt time.Time `json:"createdAt"`
	Current   bool      `json:"current"`
}

type ExportResult struct {
	Body        []byte
	ContentType string
	Disposition string
}

type TemplateSummary struct {
	ID               string    `json:"id"`
	Slug             string    `json:"slug"`
	Name             string    `json:"name"`
	Category         string    `json:"category"`
	Description      *string   `json:"description"`
	PromptGuidelines *string   `json:"promptGuidelines"`
	Version          int       `json:"version"`
	IsDefault        bool      `json:"isDefault"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type TemplateDetail struct {
	TemplateSummary
	HTML string `json:"html"`
}

type APITokenItem struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	TokenFingerprint string     `json:"tokenFingerprint"`
	Scopes           []string   `json:"scopes"`
	ExpiresAt        *time.Time `json:"expiresAt"`
	LastUsedAt       *time.Time `json:"lastUsedAt"`
	RevokedAt        *time.Time `json:"revokedAt"`
	CreatedAt        time.Time  `json:"createdAt"`
	Creator          string     `json:"creator"`
}

type CreateAPITokenRequest struct {
	Name          string   `json:"name"`
	Scopes        []string `json:"scopes,omitempty"`
	ExpiresInDays *int     `json:"expiresInDays,omitempty"`
}

type CreateAPITokenResponse struct {
	Token    string       `json:"token"`
	Metadata APITokenItem `json:"metadata"`
}
