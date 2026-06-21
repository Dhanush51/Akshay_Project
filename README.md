# OBE Question Paper Studio

Generate, review, secure, and export school assessment papers from a controlled
question bank — with first-class support for **English, Kannada, and Hindi** and
**role-based, password-protected PDFs**.

- **Backend:** Go (Gin + GORM), clean layered architecture, deterministic
  question engine (no AI), headless-Chromium PDF rendering, AES-256 encryption.
- **Frontend:** Flutter web (Riverpod + go_router + Dio).

---

## Why no AI?

Question generation is **fully deterministic**. Questions are selected from the
uploaded Excel question bank (or derived from syllabus text) using explicit,
auditable rules. The same inputs always produce the same paper — which is what
schools need. There is **no Gemini / external model dependency, no API key, and
no network call** in the generation path.

## How Kannada / Hindi PDFs work

Indic scripts require complex text shaping (glyph reordering, conjuncts, matras)
that classic PDF libraries cannot do. We render an HTML template through
**headless Chromium** (HarfBuzz shaping) with **embedded Noto Indic fonts**, then
encrypt the result. This produces correctly-shaped, print-ready papers.

## Role-based PDF protection

| Role | Password | PDF access |
|------|----------|------------|
| **Teacher** | per-paper password they set in the app (`PDF_*` user password) | open + print |
| **Principal / Admin** | `PDF_OWNER_PASSWORD` (server env) — the owner password | full, unrestricted |

Access control also applies at the API layer: teachers only see/export their own
papers; admins (principals) can access every paper.

---

## Repository layout

```
Akshay_Project/
├── backend/                 # Go API (see backend/README.md for the architecture)
│   ├── main.go              # composition root
│   ├── internal/
│   │   ├── config/          # env config + validation
│   │   ├── domain/          # entities + port interfaces (no framework deps)
│   │   ├── repository/      # GORM adapters
│   │   ├── service/         # business logic
│   │   ├── questionbank/    # deterministic parser + selector (+ tests)
│   │   ├── pdf/             # Chromium renderer + AES-256 encryptor + fonts
│   │   ├── security/        # bcrypt + JWT
│   │   ├── platform/database/
│   │   └── httpapi/         # router, handlers, middleware
│   ├── Dockerfile           # Go build + Chromium runtime
│   └── .env.example
├── frontend/                # Flutter web app
├── render.yaml              # Render (Docker) deploy config
└── DEPLOYMENT.md
```

---

## Local development

### Backend (fastest path — embedded SQLite, no DB server)

Requirements: Go 1.25+, and Chromium/Chrome installed (for PDF export).

```bash
cd backend
cp .env.example .env          # DB_DRIVER=sqlite by default
go run .                      # serves on http://localhost:8080
```

Seeded local accounts (development only):

- Admin / Principal: `admin@demo.com` / `admin123`
- Teacher: `teacher@test.com` / `Test@12345`

Quick smoke test:

```bash
curl localhost:8080/ping            # {"message":"pong"}
```

To run against Postgres instead, set `DB_DRIVER=postgres` and the `DB_*` vars.

### Run the tests

```bash
cd backend
go test ./...                       # unit tests (questionbank, etc.)
CHROME_PATH=/usr/bin/chromium go test ./internal/pdf/   # render+encrypt (needs Chromium)
```

### Frontend

Requirements: Flutter SDK (Dart 3.10+).

```bash
cd frontend
flutter pub get
flutter run -d chrome --dart-define=API_BASE_URL=http://localhost:8080/api/
```

---

## API surface

| Method | Path | Roles | Purpose |
|--------|------|-------|---------|
| POST | `/api/auth/register` | public | create teacher account |
| POST | `/api/auth/login` | public | obtain JWT |
| POST | `/api/generate/questions` | teacher, admin | generate from Excel/syllabus (multipart or JSON) |
| GET | `/api/papers` | teacher, admin | list accessible papers |
| GET/PUT | `/api/papers/:id` | teacher, admin | read / update paper (incl. `pdf_password`) |
| GET | `/api/questions/paper/:id` | teacher, admin | list a paper's questions |
| PUT/DELETE | `/api/questions/:id` | teacher, admin | edit / delete a question |
| GET | `/api/export/pdf/:id` | teacher, admin | export (encrypted) PDF — `?mode=answer_key` |
| GET | `/api/export/excel/:id` | teacher, admin | export question bank xlsx |
| GET/POST/PUT/DELETE | `/api/templates` | read: all · write: admin | manage templates |

See [`DEPLOYMENT.md`](./DEPLOYMENT.md) for production deployment.
