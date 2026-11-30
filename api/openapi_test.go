package api_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestOpenAPIContract(t *testing.T) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile("openapi.yaml")
	if err != nil {
		t.Fatalf("failed to load openapi.yaml: %v", err)
	}

	if doc.OpenAPI != "3.0.3" {
		t.Fatalf("expected OpenAPI version 3.0.3, got %q", doc.OpenAPI)
	}

	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("openapi.yaml validation failed: %v", err)
	}

	requiredTags := []string{
		"system", "auth", "orgs", "pages", "tokens",
		"templates", "settings", "audit", "admin", "setup",
	}
	tagSet := make(map[string]bool, len(doc.Tags))
	for _, tag := range doc.Tags {
		tagSet[tag.Name] = true
	}
	for _, req := range requiredTags {
		if !tagSet[req] {
			t.Errorf("missing required tag %q", req)
		}
	}

	if doc.Components == nil || doc.Components.SecuritySchemes == nil {
		t.Fatal("missing components.securitySchemes")
	}
	for _, scheme := range []string{"BearerAuth", "SessionCookie", "OidcBearerAuth"} {
		if _, ok := doc.Components.SecuritySchemes[scheme]; !ok {
			t.Errorf("missing security scheme %q", scheme)
		}
	}

	if doc.Components.Schemas == nil {
		t.Fatal("missing components.schemas")
	}
	for _, schemaName := range []string{"ErrorResponse", "QuotaExceededErrorResponse"} {
		if _, ok := doc.Components.Schemas[schemaName]; !ok {
			t.Errorf("missing schema %q", schemaName)
		}
	}

	seenOpIDs := make(map[string]string)
	for path, item := range doc.Paths.Map() {
		for method, op := range item.Operations() {
			if op.OperationID == "" {
				t.Errorf("%s %s has empty operationId", method, path)
				continue
			}
			if prev, dup := seenOpIDs[op.OperationID]; dup {
				t.Errorf("duplicate operationId %q on %s %s (previously on %s)", op.OperationID, method, path, prev)
			}
			seenOpIDs[op.OperationID] = method + " " + path
		}
	}

	expectedPaths := map[string][]string{
		"/healthz":                                      {http.MethodGet},
		"/api/auth/providers":                           {http.MethodGet},
		"/api/auth/sign-up":                             {http.MethodPost},
		"/api/auth/sign-in":                             {http.MethodPost},
		"/api/auth/sign-out":                            {http.MethodPost},
		"/api/auth/oauth/{provider}/start":              {http.MethodGet},
		"/api/auth/oauth/{provider}/callback":           {http.MethodGet},
		"/api/auth/oauth2/authorize":                    {http.MethodGet},
		"/api/auth/oauth2/token":                        {http.MethodPost},
		"/api/cli/token":                                {http.MethodPost},
		"/api/v1/me":                                    {http.MethodGet},
		"/api/v1/orgs":                                  {http.MethodGet, http.MethodPost},
		"/api/v1/orgs/active":                           {http.MethodPost},
		"/api/v1/orgs/{orgId}":                          {http.MethodGet, http.MethodPatch, http.MethodDelete},
		"/api/v1/orgs/{orgId}/transfer":                 {http.MethodPost},
		"/api/v1/orgs/{orgId}/members":                  {http.MethodGet},
		"/api/v1/orgs/{orgId}/members/{memberId}":       {http.MethodPatch, http.MethodDelete},
		"/api/v1/orgs/{orgId}/invitations":              {http.MethodPost},
		"/api/v1/orgs/{orgId}/invitations/{invitationId}": {http.MethodDelete},
		"/api/v1/invitations/{invitationId}":            {http.MethodGet},
		"/api/v1/invitations/{invitationId}/accept":     {http.MethodPost},
		"/api/v1/invitations/{invitationId}/reject":     {http.MethodPost},
		"/api/v1/pages":                                 {http.MethodGet, http.MethodPost},
		"/api/v1/pages/{id}":                            {http.MethodGet, http.MethodPut, http.MethodPatch, http.MethodDelete},
		"/api/v1/pages/{id}/export":                     {http.MethodGet},
		"/api/v1/pages/{id}/view":                       {http.MethodGet},
		"/api/v1/pages/{id}/versions":                   {http.MethodGet},
		"/api/v1/pages/{id}/versions/{versionId}/restore": {http.MethodPost},
		"/api/v1/tokens":                                {http.MethodGet, http.MethodPost},
		"/api/v1/tokens/{id}":                           {http.MethodDelete},
		"/api/v1/templates":                             {http.MethodGet, http.MethodPost},
		"/api/v1/templates/import-starters":             {http.MethodPost},
		"/api/v1/templates/{slug}":                      {http.MethodGet, http.MethodPut, http.MethodDelete},
		"/api/v1/templates/{slug}/versions":             {http.MethodGet},
		"/api/v1/templates/{slug}/versions/{versionNumber}/restore": {http.MethodPost},
		"/api/v1/settings":                              {http.MethodGet, http.MethodPatch},
		"/api/v1/audit-logs":                            {http.MethodGet},
		"/api/v1/reports":                               {http.MethodPost},
		"/api/admin/readiness":                          {http.MethodGet},
		"/api/admin/signup-policy":                      {http.MethodGet, http.MethodPatch},
		"/api/admin/unpublish":                          {http.MethodPost},
		"/api/admin/pages/deleted":                      {http.MethodGet},
		"/api/admin/pages/{id}/restore":                 {http.MethodPost},
		"/api/admin/reports":                            {http.MethodGet},
		"/api/admin/reports/{id}":                       {http.MethodPatch},
		"/api/admin/storage/profiles":                   {http.MethodGet, http.MethodPost},
		"/api/admin/storage/profiles/{id}":              {http.MethodPatch, http.MethodDelete},
		"/api/admin/storage/profiles/{id}/test":         {http.MethodPost},
		"/api/admin/storage/profiles/{id}/enable":       {http.MethodPost},
		"/api/admin/storage/profiles/{id}/disable":      {http.MethodPost},
		"/api/admin/storage/profiles/{id}/default":      {http.MethodPost},
		"/api/admin/storage/migrations":                 {http.MethodGet, http.MethodPost},
		"/api/admin/storage/migrations/{id}":            {http.MethodGet},
		"/api/setup/status":                             {http.MethodGet},
		"/api/setup/test-db":                            {http.MethodPost},
		"/api/setup/init-db":                            {http.MethodPost},
		"/api/setup/test-storage":                       {http.MethodPost},
		"/api/setup/complete":                           {http.MethodPost},
	}

	for path, methods := range expectedPaths {
		item := doc.Paths.Find(path)
		if item == nil {
			t.Errorf("missing expected path %s", path)
			continue
		}
		ops := item.Operations()
		for _, m := range methods {
			if _, ok := ops[m]; !ok {
				t.Errorf("missing method %s on path %s", m, path)
			}
		}
	}

	// Verify GET /api/v1/orgs accepts both BearerAuth (for CLI/SDK) and SessionCookie.
	listOrgsOp := doc.Paths.Find("/api/v1/orgs").Get
	if listOrgsOp == nil || listOrgsOp.Security == nil {
		t.Fatal("GET /api/v1/orgs missing security requirements")
	}
	var hasBearer, hasSession bool
	for _, req := range *listOrgsOp.Security {
		if _, ok := req["BearerAuth"]; ok {
			hasBearer = true
		}
		if _, ok := req["SessionCookie"]; ok {
			hasSession = true
		}
	}
	if !hasBearer || !hasSession {
		t.Errorf("GET /api/v1/orgs security must include both BearerAuth and SessionCookie (bearer=%v, session=%v)", hasBearer, hasSession)
	}
}
