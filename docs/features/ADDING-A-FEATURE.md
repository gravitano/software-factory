# Adding a feature

The starter ships with auth only. This guide walks through a full vertical
slice for a hypothetical `widgets` feature: migration → Go package → tests →
typed client → web and admin pages. Rename freely.

> A complete worked example (public catalog + admin CRUD, search, pagination,
> stats) is the products feature on the `variant/go-sveltekit` branch.

## 1. Migration

`apps/api/internal/db/migrations/00002_widgets.sql` (embedded, runs on API start):

```sql
-- +goose Up
CREATE TABLE widgets (
    id          uuid PRIMARY KEY,               -- UUID v7, generated in the API
    name        text NOT NULL,
    note        text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- Every list query needs an index that matches its ORDER BY.
CREATE INDEX widgets_created_idx ON widgets (created_at DESC, id DESC);

-- +goose Down
DROP TABLE widgets;
```

## 2. API package — `apps/api/internal/widgets/`

### `model.go`

```go
package widgets

import (
	"time"

	"github.com/google/uuid"

	"github.com/gits/atlas/api/internal/httpx"
)

// Schema names (Widget, CreateWidget, …) become the frontend type names.
type Widget struct {
	ID        uuid.UUID `json:"id" db:"id" format:"uuid"`
	Name      string    `json:"name" db:"name"`
	Note      *string   `json:"note" db:"note" nullable:"true"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

type CreateWidget struct {
	_    struct{} `additionalProperties:"true"`
	Name string   `json:"name"`
	Note *string  `json:"note,omitempty" nullable:"true"`
}

// UpdateWidget is a partial update: absent fields are unchanged, null clears.
type UpdateWidget struct {
	_    struct{}               `additionalProperties:"true"`
	Name httpx.Optional[string] `json:"name,omitempty" required:"false"`
	Note httpx.Optional[string] `json:"note,omitempty" required:"false"`
}

func (c *CreateWidget) validate() error {
	var p httpx.Problems
	p.Check("name", httpx.Runes(c.Name) >= 1 && httpx.Runes(c.Name) <= 200, "must be 1-200 characters")
	return p.Err()
}
```

### `repository.go`

Unexported functions taking `ctx` and `*db.DB`; use the `db.Many` / `db.One` /
`db.Scalar` / `db.Exec` helpers. `db.One` returns `nil, nil` when no row matches.

```go
package widgets

import (
	"context"

	"github.com/google/uuid"

	"github.com/gits/atlas/api/internal/db"
)

const columns = "id, name, note, created_at, updated_at"

func list(ctx context.Context, d *db.DB, limit, offset uint32) ([]Widget, error) {
	return db.Many[Widget](ctx, d,
		"SELECT "+columns+" FROM widgets ORDER BY created_at DESC, id DESC LIMIT $1 OFFSET $2",
		limit, offset)
}

func insert(ctx context.Context, d *db.DB, in CreateWidget) (*Widget, error) {
	return db.One[Widget](ctx, d,
		"INSERT INTO widgets (id, name, note) VALUES ($1, $2, $3) RETURNING "+columns,
		uuid.Must(uuid.NewV7()), in.Name, in.Note)
}
```

### `handlers.go`

```go
package widgets

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/gits/atlas/api/internal/auth"
	"github.com/gits/atlas/api/internal/db"
	"github.com/gits/atlas/api/internal/httpx"
)

type Service struct{ db *db.DB }

func NewService(d *db.DB) *Service { return &Service{db: d} }

// ListQuery is exported: huma skips params in unexported embedded structs.
type ListQuery struct {
	Page  uint32 `query:"page" default:"1"`
	Limit uint32 `query:"limit" default:"20" doc:"Clamped to 100"`
}

type listOutput struct{ Body []Widget }
type createInput struct{ Body CreateWidget }
type widgetOutput struct{ Body *Widget }

func (s *Service) Register(api, admin huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-widgets", Method: http.MethodGet, Path: "/api/widgets",
		Summary: "List widgets", Tags: []string{"Widgets"}, Errors: []int{400},
	}, s.list)

	create := huma.Operation{
		OperationID: "admin-create-widget", Method: http.MethodPost, Path: "/widgets",
		Summary: "Create a widget", Tags: []string{"Admin"},
		Security: auth.SessionSecurity, Errors: []int{400, 401, 409},
		DefaultStatus: http.StatusCreated,
	}
	huma.Register(admin, create, s.create)
}

func (s *Service) list(ctx context.Context, in *ListQuery) (*listOutput, error) {
	limit := min(max(in.Limit, 1), 100)
	items, err := list(ctx, s.db, limit, (max(in.Page, 1)-1)*limit)
	if err != nil {
		return nil, httpx.FromError(err)
	}
	return &listOutput{Body: items}, nil
}

func (s *Service) create(ctx context.Context, in *createInput) (*widgetOutput, error) {
	if err := in.Body.validate(); err != nil {
		return nil, err
	}
	w, err := insert(ctx, s.db, in.Body)
	if err != nil {
		return nil, httpx.FromError(err) // unique violations → 409
	}
	return &widgetOutput{Body: w}, nil
}
```

### Wire it up — `internal/app/app.go`

Construct the service in both `New` (with the real `*db.DB`) and `OpenAPI`
(with `nil`), pass it to `register`, and call `widgetSvc.Register(api, admin)`
next to `authSvc.Register(api)`. Add a `{Name: "Widgets"}` tag. For a named
409 message, add the constraint to the switch in `httpx.FromError`.

## 3. Tests — `apps/api/internal/app/widgets_test.go`

Use the harness (`newHarness`, `h.send`, `h.signIn`, `expectStatus`,
`expectError`); every test gets a fresh database. Cover at least: the happy
path, validation (400), not found (404) and that admin routes return 401
without a session.

## 4. Types and client

```bash
pnpm gen:api
```

Then export the schema types in `packages/api-client/src/types.ts` and add
methods in `packages/api-client/src/client.ts`:

```ts
widgets: {
  list: (params: { page?: number; limit?: number } = {}) =>
    request<Widget[]>("GET", "/api/widgets", { query: params }),
},
```

## 5. Pages

- **Web** (`apps/web/src/routes/widgets/+page.server.ts`): load through
  `$lib/server/api.ts` (`cache.get(key, () => api.widgets.list(…))`) and call
  `setHeaders({ "cache-control": PUBLIC_CACHE_CONTROL })`. Add the link in
  `site-header.svelte`.
- **Admin** (`apps/admin/src/routes/(app)/widgets/+page.ts`): load with
  `api(fetch)` and `handleLoadError`; after a mutation call `invalidateAll()`
  or `goto()`. Add the nav item in `app-shell.svelte`.

## 6. Docs and bench

- Document the endpoints in `docs/API.md` and add `docs/features/WIDGETS.md`.
- For hot paths, add a k6 scenario (see [PERFORMANCE.md](../PERFORMANCE.md#adding-a-scenario)).
