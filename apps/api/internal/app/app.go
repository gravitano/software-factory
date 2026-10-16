// Package app assembles the HTTP handler: routes, OpenAPI document and
// middleware.
package app

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/gits/atlas/api/internal/auth"
	"github.com/gits/atlas/api/internal/config"
	"github.com/gits/atlas/api/internal/db"
	"github.com/gits/atlas/api/internal/httpx"
)

// New returns the complete HTTP handler for the API.
func New(d *db.DB, cfg config.Config) http.Handler {
	mux := http.NewServeMux()
	api := register(mux, auth.NewService(d, cfg, auth.NewPasswords()))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := d.Pool.Ping(ctx); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "Service unavailable")
			return
		}
		writeJSON(w, map[string]string{"status": "ok"})
	})
	if cfg.EnableDocs {
		mux.HandleFunc("GET /api/openapi.json", func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, api.OpenAPI())
		})
		mux.HandleFunc("GET /api/docs", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(docsPage))
		})
	}
	mux.HandleFunc("/", httpx.NotFoundHandler)
	return httpx.Chain(mux)
}

// OpenAPI returns the OpenAPI document; it needs no database or environment.
func OpenAPI() ([]byte, error) {
	api := register(http.NewServeMux(), auth.NewService(nil, config.Default(), nil))
	return json.MarshalIndent(api.OpenAPI(), "", "  ")
}

func register(mux *http.ServeMux, authSvc *auth.Service) huma.API {
	httpx.Install()

	cfg := huma.DefaultConfig("Atlas API", "0.1.0")
	cfg.Info.Description = "Atlas high-performance starter API (Go + huma)."
	// Docs routes are mounted manually (only when ENABLE_DOCS=true), and no
	// `$schema` links are injected into response bodies.
	cfg.OpenAPIPath = ""
	cfg.DocsPath = ""
	cfg.SchemasPath = ""
	cfg.CreateHooks = nil
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		auth.CookieName: {Type: "apiKey", In: "cookie", Name: auth.CookieName},
	}
	cfg.Tags = []*huma.Tag{
		{Name: "Auth", Description: "Session authentication"},
		{Name: "Admin", Description: "Admin endpoints (session required)"},
	}

	api := humago.New(mux, cfg)
	// Admin operations register on this group (`/api/admin`), which enforces
	// the session; mark them with `Security: auth.SessionSecurity`.
	admin := huma.NewGroup(api, "/api/admin")
	admin.UseMiddleware(authSvc.Require(api))

	authSvc.Register(api)
	// Feature services: construct them in New and OpenAPI, pass them in, and
	// call their Register here, e.g. `widgetSvc.Register(api, admin)`.
	documentValidationAs400(api.OpenAPI())
	allowUnknownFields(api.OpenAPI())
	return api
}

// allowUnknownFields turns `additionalProperties: true` on request bodies into
// an unset keyword: unknown fields stay accepted at runtime, and generated
// client types don't gain an index signature.
func allowUnknownFields(spec *huma.OpenAPI) {
	for _, schema := range spec.Components.Schemas.Map() {
		if allowed, ok := schema.AdditionalProperties.(bool); ok && allowed {
			schema.AdditionalProperties = nil
		}
	}
}

// documentValidationAs400 replaces huma's documented 422 responses with 400,
// which is what httpx returns for validation errors.
func documentValidationAs400(spec *huma.OpenAPI) {
	for _, item := range spec.Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Delete} {
			if op == nil {
				continue
			}
			if response, ok := op.Responses["422"]; ok {
				delete(op.Responses, "422")
				if _, ok := op.Responses["400"]; !ok {
					op.Responses["400"] = response
				}
			}
		}
	}
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

const docsPage = `<!doctype html>
<html>
  <head>
    <title>Atlas API</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
  </head>
  <body>
    <script id="api-reference" data-url="/api/openapi.json"></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>
`
