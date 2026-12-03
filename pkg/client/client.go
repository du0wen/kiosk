package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptrace"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Client talks to a kioskd server over HTTP using only public OpenAPI endpoints.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// New constructs a Client targeting baseURL (accepts either server root or .../api/v1).
func New(baseURL string) *Client {
	clean := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	clean = strings.TrimSuffix(clean, "/api/v1")
	return &Client{
		BaseURL: clean,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// NewSessionClient constructs a Client with an in-memory CookieJar for browser-session workflows.
func NewSessionClient(baseURL string) *Client {
	c := New(baseURL)
	jar, _ := cookiejar.New(nil)
	c.HTTPClient.Jar = jar
	return c
}

// WithToken returns a shallow copy of Client configured with a Bearer token.
func (c *Client) WithToken(token string) *Client {
	cp := *c
	cp.Token = strings.TrimSpace(token)
	return &cp
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	httpClient := c.httpClient()
	if req.Method != http.MethodGet || req.Body != nil {
		return httpClient.Do(req)
	}

	var handshakeEOF atomic.Bool
	ctx := httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			handshakeEOF.Store(isEOF(err))
		},
	})
	resp, err := httpClient.Do(req.WithContext(ctx))
	if resp == nil && isEOF(err) && handshakeEOF.Load() && req.Context().Err() == nil {
		return httpClient.Do(req)
	}
	return resp, err
}

func isEOF(err error) bool {
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

func decodeAPIError(resp *http.Response) error {
	raw, _ := io.ReadAll(resp.Body)
	var env struct {
		Error APIError `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err == nil && env.Error.Code != "" {
		env.Error.Status = resp.StatusCode
		return &env.Error
	}
	return &APIError{
		Status:  resp.StatusCode,
		Code:    "http_error",
		Message: strings.TrimSpace(string(raw)),
	}
}

func (c *Client) doJSON(ctx context.Context, method, path string, reqBody any, headers map[string]string, dst any) error {
	var bodyReader io.Reader
	if reqBody != nil {
		switch v := reqBody.(type) {
		case []byte:
			bodyReader = bytes.NewReader(v)
		case string:
			bodyReader = strings.NewReader(v)
		default:
			b, err := json.Marshal(reqBody)
			if err != nil {
				return err
			}
			bodyReader = bytes.NewReader(b)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	if reqBody != nil {
		if _, isRaw := reqBody.([]byte); !isRaw {
			if _, isStr := reqBody.(string); !isStr {
				req.Header.Set("Content-Type", "application/json")
			}
		}
	}
	for k, v := range headers {
		if v != "" {
			req.Header.Set(k, v)
		}
	}

	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return decodeAPIError(resp)
	}
	if dst != nil && resp.StatusCode != http.StatusNoContent {
		return json.NewDecoder(resp.Body).Decode(dst)
	}
	return nil
}

// Healthz verifies that the target server responds with {"status":"ok"}.
func (c *Client) Healthz(ctx context.Context) error {
	var payload struct {
		Status string `json:"status"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/healthz", nil, nil, &payload); err != nil {
		return err
	}
	if payload.Status != "ok" {
		return fmt.Errorf("healthz status = %q, want %q", payload.Status, "ok")
	}
	return nil
}

func (c *Client) SignUpEmail(ctx context.Context, name, email, password string) (*AuthSessionResponse, error) {
	var out AuthSessionResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/auth/sign-up", map[string]string{
		"name": name, "email": email, "password": password,
	}, nil, &out)
	return &out, err
}

func (c *Client) SignInEmail(ctx context.Context, email, password string) (*AuthSessionResponse, error) {
	var out AuthSessionResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/auth/sign-in", map[string]string{
		"email": email, "password": password,
	}, nil, &out)
	return &out, err
}

func (c *Client) SignOut(ctx context.Context) error {
	return c.doJSON(ctx, http.MethodPost, "/api/auth/sign-out", nil, nil, nil)
}

func (c *Client) ExchangeOIDCToken(ctx context.Context, code, clientID, redirectURI, verifier string) (string, error) {
	var out struct {
		AccessToken string `json:"access_token"`
	}
	err := c.doJSON(ctx, http.MethodPost, "/api/auth/oauth2/token", map[string]string{
		"grant_type":    "authorization_code",
		"code":          code,
		"client_id":     clientID,
		"redirect_uri":  redirectURI,
		"code_verifier": verifier,
	}, nil, &out)
	return out.AccessToken, err
}

func (c *Client) MintCLIToken(ctx context.Context, oidcAccessToken string) (string, error) {
	var out struct {
		Token string `json:"token"`
	}
	err := c.WithToken(oidcAccessToken).doJSON(ctx, http.MethodPost, "/api/cli/token", nil, nil, &out)
	return out.Token, err
}

func (c *Client) Me(ctx context.Context) (*MeResponse, error) {
	var out MeResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/me", nil, nil, &out)
	return &out, err
}

func (c *Client) ListOrgs(ctx context.Context) ([]OrganizationSummary, error) {
	var out struct {
		Organizations []OrganizationSummary `json:"organizations"`
	}
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/orgs", nil, nil, &out)
	return out.Organizations, err
}

func (c *Client) PublishPage(ctx context.Context, htmlContent string, opts PublishOptions) (*PageCreateResponse, error) {
	var out PageCreateResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/pages", htmlContent, map[string]string{
		"Content-Type":       "text/html; charset=utf-8",
		"X-Kiosk-Title":      opts.Title,
		"X-Kiosk-Visibility": opts.Visibility,
	}, &out)
	return &out, err
}

func (c *Client) UpdatePage(ctx context.Context, id, htmlContent string, opts PublishOptions) (*PageUpdateResponse, error) {
	var out PageUpdateResponse
	err := c.doJSON(ctx, http.MethodPut, "/api/v1/pages/"+url.PathEscape(id), htmlContent, map[string]string{
		"Content-Type":       "text/html; charset=utf-8",
		"X-Kiosk-Title":      opts.Title,
		"X-Kiosk-Visibility": opts.Visibility,
	}, &out)
	return &out, err
}

func (c *Client) GetPage(ctx context.Context, id string) (*PageDetail, error) {
	var out PageDetail
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/pages/"+url.PathEscape(id), nil, nil, &out)
	return &out, err
}

func (c *Client) ListPages(ctx context.Context, cursor string) (*PageListResponse, error) {
	path := "/api/v1/pages"
	if cursor != "" {
		path += "?cursor=" + url.QueryEscape(cursor)
	}
	var out PageListResponse
	err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &out)
	return &out, err
}

func (c *Client) PatchPage(ctx context.Context, id string, patch PagePatchRequest) (*PagePatchResponse, error) {
	var out PagePatchResponse
	err := c.doJSON(ctx, http.MethodPatch, "/api/v1/pages/"+url.PathEscape(id), patch, nil, &out)
	return &out, err
}

func (c *Client) DeletePage(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, "/api/v1/pages/"+url.PathEscape(id), nil, nil, nil)
}

func (c *Client) ListPageVersions(ctx context.Context, id string) ([]PageVersionItem, error) {
	var out struct {
		Versions []PageVersionItem `json:"versions"`
	}
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/pages/"+url.PathEscape(id)+"/versions", nil, nil, &out)
	return out.Versions, err
}

func (c *Client) RestorePageVersion(ctx context.Context, id, versionID string) (*PageUpdateResponse, error) {
	var out PageUpdateResponse
	path := fmt.Sprintf("/api/v1/pages/%s/versions/%s/restore", url.PathEscape(id), url.PathEscape(versionID))
	err := c.doJSON(ctx, http.MethodPost, path, nil, nil, &out)
	return &out, err
}

func (c *Client) ExportPage(ctx context.Context, id, format string) (*ExportResult, error) {
	path := fmt.Sprintf("/api/v1/pages/%s/export?format=%s", url.PathEscape(id), url.QueryEscape(format))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, decodeAPIError(resp)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return &ExportResult{
		Body:        b,
		ContentType: resp.Header.Get("Content-Type"),
		Disposition: resp.Header.Get("Content-Disposition"),
	}, nil
}

func (c *Client) ImportStarterTemplates(ctx context.Context) (int, error) {
	var out struct {
		ImportedCount int `json:"importedCount"`
	}
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/templates/import-starters", nil, nil, &out)
	return out.ImportedCount, err
}

func (c *Client) ListTemplates(ctx context.Context, category string) ([]TemplateSummary, error) {
	path := "/api/v1/templates"
	if category != "" {
		path += "?category=" + url.QueryEscape(category)
	}
	var out struct {
		Templates []TemplateSummary `json:"templates"`
	}
	err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &out)
	return out.Templates, err
}

func (c *Client) GetTemplate(ctx context.Context, slug string, version int) (*TemplateDetail, error) {
	path := "/api/v1/templates/" + url.PathEscape(slug)
	if version > 0 {
		path += "?version=" + strconv.Itoa(version)
	}
	var out TemplateDetail
	err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &out)
	return &out, err
}

func (c *Client) CreateToken(ctx context.Context, req CreateAPITokenRequest) (*CreateAPITokenResponse, error) {
	var out CreateAPITokenResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/tokens", req, nil, &out)
	return &out, err
}

func (c *Client) ListTokens(ctx context.Context) ([]APITokenItem, error) {
	var out struct {
		Tokens []APITokenItem `json:"tokens"`
	}
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/tokens", nil, nil, &out)
	return out.Tokens, err
}

func (c *Client) RevokeToken(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, "/api/v1/tokens/"+url.PathEscape(id), nil, nil, nil)
}
