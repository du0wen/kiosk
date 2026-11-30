package cli

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"time"

	"github.com/du0wen/kiosk/pkg/client"
)

const cliClientID = "kiosk-cli"

func DefaultBrowserOpener(targetURL string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", targetURL)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL)
	default:
		cmd = exec.Command("xdg-open", targetURL)
	}
	return cmd.Start()
}

func randomBase64URL(numBytes int) string {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func bindLoopbackListener() (net.Listener, int, error) {
	for _, port := range []int{53847, 53848, 53849, 0} {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			return ln, ln.Addr().(*net.TCPAddr).Port, nil
		}
	}
	return nil, 0, errors.New("failed to bind local callback port")
}

func BrowserLogin(ctx context.Context, apiBase string, opener func(string) error, stdout io.Writer) (string, error) {
	appOrigin := AppOriginFromAPIBase(apiBase)
	verifier := randomBase64URL(32)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	state := randomBase64URL(16)

	ln, port, err := bindLoopbackListener()
	if err != nil {
		return "", err
	}
	defer ln.Close()

	redirectURI := fmt.Sprintf("http://127.0.0.1:%d/callback", port)
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {cliClientID},
		"redirect_uri":          {redirectURI},
		"scope":                 {"openid"},
		"state":                 {state},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}
	authURL := appOrigin + "/api/auth/oauth2/authorize?" + q.Encode()

	_, _ = fmt.Fprintf(stdout, "Opening your browser to log in:\n  %s\n", authURL)
	if opener != nil {
		_ = opener(authURL)
	}

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/callback" {
				http.NotFound(w, r)
				return
			}
			if r.URL.Query().Get("state") != state {
				http.Error(w, "State mismatch", http.StatusBadRequest)
				errCh <- errors.New("login callback state mismatch")
				return
			}
			if oauthErr := r.URL.Query().Get("error"); oauthErr != "" {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write([]byte("<!doctype html><html><body style=\"background:#faf9f5;color:#141413;font-family:'Plus Jakarta Sans',system-ui,sans-serif;display:grid;place-items:center;min-height:100vh;margin:0\"><div style=\"background:#fff;border:1px solid #ded9ce;border-radius:12px;padding:32px;max-width:400px\"><h2 style=\"font-family:'Newsreader','Iowan Old Style',Georgia,serif;font-weight:500;margin:0 0 8px\">Authorization cancelled</h2><p style=\"color:#5e5d59;font-size:14px;margin:0\">No token was issued. You may close this tab and return to your terminal.</p></div></body></html>"))
				errCh <- fmt.Errorf("authorization cancelled (%s)", oauthErr)
				return
			}
			code := r.URL.Query().Get("code")
			if code == "" {
				http.Error(w, "Missing authorization code", http.StatusBadRequest)
				errCh <- errors.New("login callback missing authorization code")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<!doctype html><html><body style=\"background:#faf9f5;color:#141413;font-family:'Plus Jakarta Sans',system-ui,sans-serif;display:grid;place-items:center;min-height:100vh;margin:0\"><div style=\"background:#fff;border:1px solid #ded9ce;border-radius:12px;padding:32px;max-width:400px\"><h2 style=\"font-family:'Newsreader','Iowan Old Style',Georgia,serif;font-weight:500;margin:0 0 8px\">Logged in to Kiosk</h2><p style=\"color:#5e5d59;font-size:14px;margin:0\">Authentication succeeded. You may close this tab and return to your terminal.</p></div></body></html>"))
			codeCh <- code
		}),
	}

	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	var code string
	select {
	case code = <-codeCh:
	case cbErr := <-errCh:
		return "", cbErr
	case <-time.After(3 * time.Minute):
		return "", errors.New("timed out waiting for browser login")
	case <-ctx.Done():
		return "", ctx.Err()
	}

	sdk := client.New(apiBase)
	oidcToken, err := sdk.ExchangeOIDCToken(ctx, code, cliClientID, redirectURI, verifier)
	if err != nil {
		return "", fmt.Errorf("token exchange failed: %w", err)
	}
	apiToken, err := sdk.MintCLIToken(ctx, oidcToken)
	if err != nil {
		return "", fmt.Errorf("CLI token mint failed: %w", err)
	}
	return apiToken, nil
}
