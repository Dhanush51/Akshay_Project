# Deployment Guide

This project deploys as two services:

- Frontend: Flutter web static app on Vercel.
- Backend: Go/Gin API on Render with PostgreSQL.

## 1. Prepare The Repository

Push the project to GitHub with this structure:

```text
Akshay_Project/
  backend/
  frontend/
  render.yaml
  DEPLOYMENT.md
```

Do not commit `backend/.env`, local executables, `frontend/build`, uploads, or PDFs.

## 2. Deploy The Backend To Render

1. Create a PostgreSQL database on Render.
2. Create a new Web Service from the GitHub repo.
3. Set the service root directory to `backend`.
4. Use:

```text
Runtime: Go
Build Command: go build -tags netgo -ldflags "-s -w" -o app .
Start Command: ./app
Health Check Path: /ping
```

5. Set environment variables:

```text
GIN_MODE=release
DB_HOST=<Render Postgres host>
DB_PORT=<Render Postgres port, usually 5432>
DB_USER=<Render Postgres user>
DB_PASSWORD=<Render Postgres password>
DB_NAME=<Render Postgres database>
DB_SSLMODE=require
JWT_SECRET=<generate at least 32 random characters>
GEMINI_API_KEY=<your Gemini API key>
GEMINI_MODEL=gemini-flash-latest
AI_ALLOW_FALLBACK=false
ALLOWED_ORIGIN=https://<your-vercel-domain>
```

Optional seed variables:

```text
SEED_ADMIN_PASSWORD=<strong admin password>
SEED_TEST_PASSWORD=<strong teacher test password>
```

6. Deploy and verify:

```text
https://<your-render-service>.onrender.com/ping
```

Expected response:

```json
{"message":"pong"}
```

## 3. Deploy The Frontend To Vercel

Flutter is not a built-in Vercel framework, so use one of these options.

### Option A: Local Build Then Static Deploy

From `frontend`:

```powershell
flutter pub get
flutter build web --release --pwa-strategy=none --dart-define=API_BASE_URL=https://<your-render-service>.onrender.com/api/
Copy-Item vercel.json build/web/vercel.json
cd build/web
vercel --prod
```

When Vercel asks for project settings, deploy the current directory as a static site.

### Option B: Vercel Git Deploy

In Vercel, import the repo and set:

```text
Root Directory: frontend
Framework Preset: Other
Build Command: flutter build web --release --pwa-strategy=none --dart-define=API_BASE_URL=https://<your-render-service>.onrender.com/api/
Output Directory: build/web
Install Command: flutter pub get
```

This only works if the Vercel build environment has Flutter available. If it does not, use Option A or a GitHub Action that installs Flutter and deploys `build/web`.

## 4. Update CORS

After Vercel gives you the production frontend URL, return to Render and set:

```text
ALLOWED_ORIGIN=https://<your-vercel-domain>
```

For preview deployments, you can use a comma-separated allowlist:

```text
ALLOWED_ORIGIN=https://app.example.com,https://your-preview.vercel.app
```

Redeploy or restart the Render service after changing env vars.

## 5. Production Checks

Run these after both deployments:

```text
GET https://<render-service>/ping
POST https://<render-service>/api/auth/login
Open https://<vercel-app>
Login from the Vercel app
Generate from an uploaded Excel question bank
Export PDF
```

## Notes

- `API_BASE_URL` is compiled into Flutter at build time. Rebuild the frontend whenever the backend URL changes.
- The backend stores uploaded Excel files on local disk temporarily. This is acceptable for short single-instance tests, but production should use object storage such as S3/R2 or combine upload and generation into one request.
- Keep `AI_ALLOW_FALLBACK=false` in production so broken AI configuration fails clearly instead of generating local fallback content.
