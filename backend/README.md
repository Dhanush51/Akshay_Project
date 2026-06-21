# Backend — OBE Question Paper Studio API

Go (Gin + GORM) service following a clean, layered architecture.

## Architecture

```
            ┌─────────────────────────────────────────────┐
 HTTP  ───▶ │ httpapi (router, handlers, middleware)       │  transport
            ├─────────────────────────────────────────────┤
            │ service (auth, generator, paper, export)     │  business logic
            ├─────────────────────────────────────────────┤
            │ repository (GORM)   pdf (Chromium+pdfcpu)     │  adapters
            ├─────────────────────────────────────────────┤
            │ domain (entities + PORT interfaces)          │  core (no deps)
            └─────────────────────────────────────────────┘
```

**Dependency rule:** dependencies point inward. `domain` depends on nothing;
`service` depends only on `domain` ports; concrete adapters (`repository`,
`pdf`) implement those ports. `main.go` is the single composition root that
wires concrete implementations to the abstractions.

### Design patterns / SOLID

- **Dependency Inversion:** services depend on `domain` interfaces
  (`PaperRepository`, `PDFRenderer`, `PDFEncryptor`), not concrete types.
- **Strategy:** `PDFRenderer` is an interface — the Chromium engine is one
  implementation and can be swapped without touching services.
- **Single Responsibility:** parsing, selection, document building, rendering,
  and encryption are separate units. Handlers only translate HTTP ↔ services.
- **Repository pattern:** all GORM access is isolated in `repository/`.
- **Open/Closed:** new languages or renderers are added without modifying
  existing call sites.

## Packages

| Package | Responsibility |
|---------|----------------|
| `internal/config` | env loading + validation (typed `Config`) |
| `internal/domain` | entities, port interfaces, sentinel errors, PDF view model |
| `internal/repository` | GORM implementations of the repository ports |
| `internal/service` | business logic (auth, generation, papers, export, templates) |
| `internal/questionbank` | deterministic Excel parser + rule-based selector |
| `internal/pdf` | HTML template, embedded fonts, Chromium renderer, AES-256 encryptor |
| `internal/security` | bcrypt password hashing + JWT issuing/validation |
| `internal/platform/database` | GORM connection (Postgres/SQLite) + migration |
| `internal/httpapi` | router, handlers, middleware |

## Security measures

- Passwords hashed with **bcrypt** (cost 12); never serialised to JSON.
- **JWT** HS256 with typed claims; secret required (≥32 chars) in release.
- **AES-256** PDF encryption with separate teacher (user) and principal (owner)
  passwords; PDF passwords never returned in JSON.
- Strict **CORS allowlist**, security headers, request size limits.
- **Rate limiting** with periodic eviction (bounded memory).
- Role-scoped data access (teachers see only their papers).
- No secrets or DB credentials hardcoded; all via environment.

## Configuration

See [`.env.example`](./.env.example). Key variables: `APP_ENV`, `DB_DRIVER`
(`postgres`|`sqlite`), `JWT_SECRET`, `PDF_OWNER_PASSWORD`, `ALLOWED_ORIGIN`,
`CHROME_PATH`.

## Build & run

```bash
go run .                               # local (uses .env)
go build -o app .                      # binary
docker build -t obe-backend .          # production image (bundles Chromium)
```

## Tests

```bash
go test ./...
CHROME_PATH=/usr/bin/chromium go test ./internal/pdf/   # render integration test
```
