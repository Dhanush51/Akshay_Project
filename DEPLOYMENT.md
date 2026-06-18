# Deployment Guide

Two services:

- **Backend:** Go/Gin API on Render, deployed as a **Docker** image (the image
  bundles Chromium for Kannada/Hindi PDF rendering) with PostgreSQL.
- **Frontend:** Flutter web static app on Vercel.

There is **no AI provider** to configure — question generation is deterministic.

## 1. Repository structure

```text
Akshay_Project/
  backend/            # includes Dockerfile
  frontend/
  render.yaml
  DEPLOYMENT.md
```

Do not commit `backend/.env`, local databases (`*.db`), `frontend/build`, or PDFs.

## 2. Deploy the backend to Render (Docker)

1. Create a PostgreSQL database on Render.
2. Create a **Web Service** from the GitHub repo. `render.yaml` already sets:
   - `runtime: docker`, `rootDir: backend`, `dockerfilePath: ./Dockerfile`
   - health check `/ping`
   - **Plan:** use `starter` or higher — Chromium needs more memory than the free tier.
3. Set environment variables:

```text
APP_ENV=release
DB_DRIVER=postgres
DB_HOST=<Render Postgres host>
DB_PORT=5432
DB_USER=<user>
DB_PASSWORD=<password>
DB_NAME=<database>
DB_SSLMODE=require
JWT_SECRET=<>=32 random chars>            # or let render.yaml generate it
PDF_OWNER_PASSWORD=<principal master password>   # full PDF access for admin
ALLOWED_ORIGIN=https://<your-vercel-domain>
```

Optional seed accounts:

```text
SEED_ADMIN_PASSWORD=<strong admin password>
SEED_TEST_PASSWORD=<strong teacher test password>
```

4. Deploy and verify: `https://<service>.onrender.com/ping` → `{"message":"pong"}`.

> The Dockerfile installs Chromium and sets `CHROME_PATH=/usr/bin/chromium`.
> Indic fonts are embedded in the Go binary, so no font packages are required.

## 3. Deploy the frontend to Vercel

Flutter is not a built-in Vercel framework. Build locally and deploy the static
output (simplest), or use a GitHub Action that installs Flutter.

### Option A: Local build then static deploy

```bash
cd frontend
flutter pub get
flutter build web --release --pwa-strategy=none \
  --dart-define=API_BASE_URL=https://<service>.onrender.com/api/
cp vercel.json build/web/vercel.json
cd build/web
vercel --prod
```

### Option B: Vercel Git deploy

```text
Root Directory: frontend
Framework Preset: Other
Build Command: flutter build web --release --pwa-strategy=none --dart-define=API_BASE_URL=https://<service>.onrender.com/api/
Output Directory: build/web
Install Command: flutter pub get
```

(Only works if the Vercel build image has Flutter; otherwise use Option A.)

## 4. CORS

After Vercel gives you the production URL, set on Render:

```text
ALLOWED_ORIGIN=https://<your-vercel-domain>
```

Comma-separated allowlist is supported for previews:

```text
ALLOWED_ORIGIN=https://app.example.com,https://preview.vercel.app
```

Restart the Render service after changing env vars.

## 5. Production smoke checks

```text
GET  https://<service>/ping
POST https://<service>/api/auth/login
Open https://<vercel-app> and sign in
Generate a paper from an uploaded Excel question bank (try Kannada/Hindi)
Set a PDF password, then Export PDF and confirm it opens with that password
```

## Notes

- `API_BASE_URL` is compiled into Flutter at build time — rebuild the frontend
  whenever the backend URL changes.
- Generation and export are stateless and write nothing to local disk
  (uploads are processed in-memory), which keeps the service horizontally scalable.
- The principal/admin (`PDF_OWNER_PASSWORD`) can open any exported PDF with full
  permissions; teachers open with the per-paper password they set.
