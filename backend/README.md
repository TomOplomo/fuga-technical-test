# FUGA — candidate tracking API

Go API (Gin, GORM, PostgreSQL, Docker) for the FUGA hiring module.
Layout: `handler → service → repository`.

## Project layout

```
cmd/server/main.go       entry point (migrate, seed demo accounts, serve)
internal/
  config/                environment variables, validated at startup
  database/              PostgreSQL connection, migrations, demo seed
  logger/                zerolog setup
  models/                tables (User)
  repository/            database access
  services/              business rules
  handler/http/          HTTP handlers and DTOs
  middleware/            auth (JWT), roles, CORS, request logs
  auth/                  JWT creation and verification
  server/                routes and HTTP server
```

## Roles and login

Two roles: `hr` (RH) and `manager` (restaurant manager or chef). One demo account per role is
created at startup. There is no password: the front offers "log in as HR" / "log in as manager".

| Method | Route | Auth | |
|---|---|---|---|
| GET | `/health` | — | API + database status |
| POST | `/api/v1/auth/login` | — | body `{"role":"hr"}` or `{"role":"manager"}` → `access_token` |
| GET | `/api/v1/users/me` | Bearer | current account |

Restrict a route to a role with `middleware.RequireRole(users, models.RoleHR)` after `AuthMiddleware`.

## Getting started

```bash
cp .env.example .env
# set JWT_SECRET to the output of: openssl rand -hex 32
make up          # start the API and PostgreSQL
make up LOGS=1   # same, then stream the API logs
make psql        # open psql in the database
make down        # stop everything and delete the database volume
```

API: http://localhost:8080
