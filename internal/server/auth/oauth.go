package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/du0wen/kiosk/internal/server/config"
	"golang.org/x/oauth2"
)

type ExternalIdentity struct {
	Provider  string
	Subject   string
	Email     string
	Name      string
	AvatarURL string
}

func BuildOAuth2Config(rt *config.RuntimeConfig, provider string) (*oauth2.Config, string, error) {
	redirectURL := fmt.Sprintf("%s/api/auth/oauth/%s/callback", strings.TrimRight(rt.AppOrigin, "/"), provider)
	switch provider {
	case "github":
		if rt.GitHubOAuth == nil || rt.GitHubOAuth.ClientID == "" {
			return nil, "", errors.New("github oauth is not configured")
		}
		return &oauth2.Config{
			ClientID:     rt.GitHubOAuth.ClientID,
			ClientSecret: rt.GitHubOAuth.ClientSecret,
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://github.com/login/oauth/authorize",
				TokenURL: "https://github.com/login/oauth/access_token",
			},
			RedirectURL: redirectURL,
			Scopes:      []string{"read:user", "user:email"},
		}, "", nil
	case "google":
		if rt.GoogleOAuth == nil || rt.GoogleOAuth.ClientID == "" {
			return nil, "", errors.New("google oauth is not configured")
		}
		return &oauth2.Config{
			ClientID:     rt.GoogleOAuth.ClientID,
			ClientSecret: rt.GoogleOAuth.ClientSecret,
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
				TokenURL: "https://oauth2.googleapis.com/token",
			},
			RedirectURL: redirectURL,
			Scopes:      []string{"openid", "email", "profile"},
		}, "https://openidconnect.googleapis.com/v1/userinfo", nil
	case "oidc":
		if rt.OIDCProvider == nil || rt.OIDCProvider.IssuerURL == "" {
			return nil, "", errors.New("oidc provider is not configured")
		}
		iss := strings.TrimRight(rt.OIDCProvider.IssuerURL, "/")
		return &oauth2.Config{
			ClientID:     rt.OIDCProvider.ClientID,
			ClientSecret: rt.OIDCProvider.ClientSecret,
			Endpoint: oauth2.Endpoint{
				AuthURL:  iss + "/authorize",
				TokenURL: iss + "/token",
			},
			RedirectURL: redirectURL,
			Scopes:      []string{"openid", "email", "profile"},
		}, iss + "/userinfo", nil
	default:
		return nil, "", fmt.Errorf("unsupported oauth provider %q", provider)
	}
}

func FetchExternalIdentity(ctx context.Context, rt *config.RuntimeConfig, provider, code string) (*ExternalIdentity, error) {
	ocfg, userInfoURL, err := BuildOAuth2Config(rt, provider)
	if err != nil {
		return nil, err
	}
	tok, err := ocfg.Exchange(ctx, code)
	if err != nil {
		return nil, err
	}
	client := ocfg.Client(ctx, tok)

	if provider == "github" {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
		req.Header.Set("Accept", "application/vnd.github+json")
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var ghUser struct {
			ID        int64  `json:"id"`
			Login     string `json:"login"`
			Name      string `json:"name"`
			Email     string `json:"email"`
			AvatarURL string `json:"avatar_url"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&ghUser); err != nil {
			return nil, err
		}
		email := strings.TrimSpace(ghUser.Email)
		if email == "" {
			eReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user/emails", nil)
			eReq.Header.Set("Accept", "application/vnd.github+json")
			if eResp, err := client.Do(eReq); err == nil {
				defer eResp.Body.Close()
				var emails []struct {
					Email    string `json:"email"`
					Primary  bool   `json:"primary"`
					Verified bool   `json:"verified"`
				}
				_ = json.NewDecoder(eResp.Body).Decode(&emails)
				for _, item := range emails {
					if item.Primary && item.Verified {
						email = item.Email
						break
					}
				}
			}
		}
		if ghUser.ID == 0 || email == "" {
			return nil, errors.New("github account did not provide a verified email")
		}
		name := strings.TrimSpace(ghUser.Name)
		if name == "" {
			name = ghUser.Login
		}
		return &ExternalIdentity{
			Provider:  "github",
			Subject:   fmt.Sprintf("%d", ghUser.ID),
			Email:     strings.ToLower(email),
			Name:      name,
			AvatarURL: ghUser.AvatarURL,
		}, nil
	}

	resp, err := client.Get(userInfoURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var oidcUser struct {
		Sub     string `json:"sub"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&oidcUser); err != nil {
		return nil, err
	}
	if oidcUser.Sub == "" || oidcUser.Email == "" {
		return nil, errors.New("identity provider did not return sub and email")
	}
	name := strings.TrimSpace(oidcUser.Name)
	if name == "" {
		name = strings.Split(oidcUser.Email, "@")[0]
	}
	return &ExternalIdentity{
		Provider:  provider,
		Subject:   oidcUser.Sub,
		Email:     strings.ToLower(strings.TrimSpace(oidcUser.Email)),
		Name:      name,
		AvatarURL: oidcUser.Picture,
	}, nil
}
