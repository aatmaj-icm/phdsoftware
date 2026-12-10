# PhD Masters Registry

Local registry for faculties, subjects, research centres, fees, guides, co-guides, referees, and scholars. Postgres 16, a Go chi API (GORM), and a Next.js App Router UI.

## Run

Host port 5432 is often already taken, so Compose publishes Postgres on **5433** by default (`HOST_DB_PORT`). Inside the Compose network the API still uses `db:5432`.

```bash
docker compose up --build
```

To bind Postgres to 5432 when that port is free:

```bash
HOST_DB_PORT=5432 docker compose up --build
```

- Web UI: http://localhost:3000
- API: http://localhost:8080
- Postgres: `localhost:5433` (user/password/db `phd` / `phd` / `phd`)

Database only:

```bash
docker compose up -d db
```

## Environment

Copy `.env.example`. Compose sets the API variables itself.

| Variable | Local default | Compose |
| --- | --- | --- |
| `DATABASE_URL` | `postgres://phd:phd@localhost:5433/phd?sslmode=disable` | `postgres://phd:phd@db:5432/phd?sslmode=disable` |
| `JWT_SECRET` | `dev-secret-change-me` | same |
| `UPLOAD_DIR` | `./uploads` | `/data/uploads` (named volume) |
| `API_PORT` | `8080` | `8080` |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080` | build arg for the web image |

If you set `HOST_DB_PORT=5432`, point host `DATABASE_URL` at port 5432.

## Seed logins

Passwords are bcrypt hashes, re-applied on startup.

| Email | Password | Role |
| --- | --- | --- |
| admin@phd.local | Admin@123 | admin (GET, POST, PUT, DELETE) |
| entry@phd.local | Entry@123 | data_entry (GET, POST, PUT) |
| viewer@phd.local | Viewer@123 | viewer (GET only) |

## API sketch

JSON errors are `{"error":"message"}`. Lists are `{"data":[],"total":0,"page":1,"page_size":20}`. Send `Authorization: Bearer <token>`.

- `POST /api/auth/login` `{"email","password"}` → `{"token","user":{id,email,role,name}}`
- `GET /api/auth/me`
- `GET /api/{resource}?q=&page=&page_size=` page is 1-based, page size defaults to 20 and caps at 100
- `GET /api/{resource}/export?format=xlsx|csv&q=`
- `GET /api/{resource}/{id}` preloads foreign keys (and subjects for centres and guides)
- `POST` and `PUT /api/{resource}` data entry and admin. `PUT` replaces the row
- `DELETE /api/{resource}/{id}` admin only, soft delete. `409` when a live child still references the row
- `GET` and `PUT /api/research-centres/{id}/subjects` body `{"subject_ids":[1,2]}`. A subject belongs to at most one live centre
- `GET` and `PUT /api/guides/{id}/subjects` same body. Pairs are unique. A guide may share subjects
- `GET /api/lookups/faculties|subjects|research-centres|guides|referees|co-guides` → `[{id,label}]`. Optional `faculty_id` and, for guides, `subject_id`
- `GET /api/lookups/static/{code}` seeded codes (`gender`, `category`, `fees_status`, …)
- `GET /api/reports/templates`
- `POST /api/reports/generate` `{"template","scholar_id","format":"docx"|"html"}` data entry and admin
- `POST /api/scholars/{id}/documents` multipart `file` + `category` (pdf, png, jpeg, docx, max 10MB)
- `GET /api/scholars/{id}/documents`
- `GET /api/scholars/{id}/documents/{docId}/download`
- `DELETE /api/scholars/{id}/documents/{docId}` admin, soft-deletes the row and leaves the file

Resources: `faculties`, `subjects`, `research-centres`, `fees`, `guides`, `co-guides`, `referees`, `scholars`.

Scholar create/update returns `422` when the guide's live scholar count would exceed `max_scholars` (`max_scholars` 0 means unlimited).

Field lengths, keys, and delete rules are in [docs/erd.md](docs/erd.md). Report placeholders are in [docs/reports.md](docs/reports.md).

## Tests

```bash
docker compose up -d db
cd backend
DATABASE_URL=postgres://phd:phd@localhost:5433/phd?sslmode=disable go test ./...
cd ../frontend
npm install
npm run build
```

Schema changes come from `backend/migrations` (golang-migrate), applied on API startup.
