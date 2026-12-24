# GoAuth

[![GoAuth CI](https://github.com/muhammadasad70/GoAuth/actions/workflows/ci.yml/badge.svg)](https://github.com/muhammadasad70/GoAuth/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-Backend-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)

**GoAuth** is a containerized authentication REST API built with Go, PostgreSQL and Redis. It provides password-based registration and login, signed JWT access tokens, Redis-backed session validation and revocation, and per-IP rate limiting.

The project demonstrates backend engineering practices beyond CRUD: layered application design, dependency injection, database migrations, automated tests, GitHub Actions CI, container image publishing to GHCR, and a tested deployment on AWS EC2.

> **Deployment status:** The application has been deployed and its core authentication flow verified on AWS EC2. **Public HTTPS access and automated CD to EC2 are not yet configured.** This is a learning/portfolio project, not an audited production authentication service.

## Features

- **Registration:** Email validation, password-length validation, bcrypt password hashing, PostgreSQL persistence.
- **Login:** Credential verification and HS256 JWT issuance, with a **15-minute access-token lifetime**.
- **Revocable sessions:** Cryptographically random session IDs stored in Redis with a TTL; protected endpoints validate both the JWT and the Redis session.
- **Logout:** Deletes the Redis session, invalidating the corresponding JWT before its expiration.
- **Rate limiting:** Redis-backed fixed-window per-client-IP limits (registration: **3/min**, login: **5/min**).
- **Migrations:** Versioned SQL migrations run as a dedicated Docker Compose service before the API starts.
- **CI and containers:** GitHub Actions runs build, vet and tests, then builds an AMD64 image and publishes it to GitHub Container Registry on pushes to `main`.

## Tech stack

| Layer | Technology |
| --- | --- |
| Language / HTTP | Go, `net/http` |
| Database | PostgreSQL 16, `pgx` |
| Cache / sessions / rate limiting | Redis 7, `go-redis` |
| Authentication | JWT (`golang-jwt/jwt/v5`), bcrypt |
| Containers | Docker, Docker Compose |
| Migrations | `golang-migrate` |
| CI / image registry | GitHub Actions, GHCR |
| Deployment validated on | AWS EC2, Ubuntu Linux |

## Architecture

```mermaid
flowchart TD
    Client[HTTP client] --> API[GoAuth net/http API]
    API --> RateLimit[Redis rate-limit middleware]
    RateLimit --> Handler[HTTP handlers]
    Handler --> Service[Auth service]
    Service --> Repo[User repository]
    Repo --> DB[(PostgreSQL)]
    Service --> Sessions[Redis session store]
    Sessions --> Redis[(Redis)]
    API --> JWT[JWT validation middleware]
    JWT --> Redis
    Migrate[Migration container] --> DB
```

For deployment, the GoAuth image is built by GitHub Actions, published to **GHCR**, and pulled by Docker Compose on an **AWS EC2 instance**. PostgreSQL and Redis run as separate containers. The EC2 Compose configuration binds the API to `127.0.0.1:8080` so it is not directly published to the internet.

## API endpoints

| Method | Route | Authentication | Description |
| --- | --- | --- | --- |
| `GET` | `/health` | No | Health check |
| `POST` | `/register` | No | Create an account |
| `POST` | `/login` | No | Obtain a JWT and Redis session |
| `GET` | `/profile` | Bearer JWT | Access a protected profile |
| `POST` | `/logout` | Bearer JWT | Revoke the current session |

### Example requests

**Health check**

```bash
curl -i http://localhost:8080/health
```

The body is plain text: `GoAuth api is running`.

**Register**

```bash
curl -i -X POST http://localhost:8080/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@example.com","password":"ExamplePass123!"}'
```

Expected on success: **`201 Created`**, with a JSON response containing `user_id` and `message`.

**Login**

```bash
curl -i -X POST http://localhost:8080/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@example.com","password":"ExamplePass123!"}'
```

Expected on success: **`200 OK`**, with fields `user_id`, `access_token`, `token_type` and `expire_in` (seconds; current implementation uses this exact key).

**Protected profile and logout**

```bash
# Use the access_token returned by /login; do not commit or share it.
read -rsp 'JWT: ' TOKEN; echo
curl -i http://localhost:8080/profile -H "Authorization: Bearer $TOKEN"
curl -i -X POST http://localhost:8080/logout -H "Authorization: Bearer $TOKEN"
curl -i http://localhost:8080/profile -H "Authorization: Bearer $TOKEN"
unset TOKEN
```

Expected status sequence: **`200` → `204` → `401`**. Run the commands promptly because access tokens expire after 15 minutes.

## Getting started (Docker Compose)

### Prerequisites

- Git
- Docker Engine / Docker Desktop with Compose v2
- Access to the public GHCR image `ghcr.io/muhammadasad70/goauth:latest`

### 1. Clone the repository

```bash
git clone https://github.com/muhammadasad70/GoAuth.git
cd GoAuth
```

### 2. Configure local secrets

Create a `.env` file in the repository root. This file is ignored by Git.

```bash
umask 077
printf 'DB_PASSWORD=%s\nJWT_SECRET=%s\n' \
  "$(openssl rand -hex 24)" \
  "$(openssl rand -hex 32)" > .env
```

The Compose file supplies `DATABASE_URL` and `REDIS_ADDR` internally. The application requires `JWT_SECRET` to be at least 32 bytes. Never commit real credentials or paste them into issues or logs.

### 3. Start services

```bash
docker compose config --quiet
docker compose pull
docker compose up -d --no-build
docker compose ps -a
```

Expected: `db` and `redis` healthy; `migrate` **exited (0)**; `api` running. The migration service runs on startup and exits once schema updates have completed.

> **Private-image note:** If the GHCR package is private, pulling requires GitHub package read access. You can alternatively build your own image with `docker compose build` after adapting the API service configuration for local builds.

### 4. Verify

```bash
curl -i http://localhost:8080/health
```

The Compose configuration publishes **only to the host loopback interface** (`127.0.0.1:8080`). This is intended for local checks or a future HTTPS reverse proxy; it is **not** a public endpoint.

### 5. Inspect and stop

```bash
docker compose logs --tail=50 api
docker compose down
```

`docker compose down` leaves named PostgreSQL and Redis volumes intact. **Do not use `down -v` unless you intend to delete persisted data.**

## Local testing

```bash
go test ./...
go test ./... -race
go test ./... -cover
go vet ./...
```

The test suite includes JWT/token, AuthService (with fake dependencies), and HTTP-handler checks. The test suite is still being expanded; comprehensive integration, load and security testing are future work.

## CI and image publishing

The [GitHub Actions workflow](https://github.com/muhammadasad70/GoAuth/actions/workflows/ci.yml) runs on pushes and pull requests targeting `main`. It:

1. Downloads dependencies and compiles GoAuth.
2. Runs `go vet` and automated tests.
3. Builds a Linux AMD64 container image.
4. Publishes `ghcr.io/muhammadasad70/goauth:latest` on pushes to `main`.

**CI is implemented.** Automated deployment from GitHub Actions to AWS EC2 (**CD**) is not yet implemented.

## Deployment notes

The AWS deployment was validated on a small EC2 instance running Docker Compose with separate GoAuth, PostgreSQL and Redis containers. The instance used a prebuilt image from GHCR to avoid compiling Go on a memory-constrained server. Health, registration, login, protected profile and logout were verified from the EC2 host.

- The API is bound to `127.0.0.1:8080`; an HTTPS reverse proxy and public domain/hostname are **pending**.
- Database and Redis ports are **not** published to the EC2 host.
- Keep SSH access restricted to trusted IPs and use strong per-environment secrets.
- For a real public deployment, add HTTPS, monitoring, backups, secrets management and operational hardening before handling real user data.

## Project layout

```text
GoAuth/
├── .github/workflows/ci.yml    # CI and GHCR publication
├── cmd/api/                    # Application entry point
├── internal/
│   ├── cache/                  # Redis client
│   ├── config/                 # App configuration
│   ├── database/               # PostgreSQL connection
│   ├── handler/                # HTTP handlers
│   ├── middleware/             # JWT authentication, rate limits
│   ├── model/                  # Domain models
│   ├── ratelimit/              # Redis rate-limit implementation
│   ├── repository/             # Persistence
│   ├── service/                # Business logic
│   ├── session/                # Redis sessions
│   └── token/                  # JWT issuance and verification
├── migrations/                 # SQL migration versions
├── compose.yaml
├── Dockerfile
├── go.mod
└── go.sum
```

## Roadmap

- [x] JWT authentication with Redis-backed session revocation
- [x] Per-IP Redis rate limiting
- [x] Docker Compose and database migrations
- [x] Automated Go CI and GHCR image publishing
- [x] Tested deployment on AWS EC2
- [ ] Public HTTPS reverse proxy and domain/hostname
- [ ] Automated CD to AWS
- [ ] Broader integration and security tests
- [ ] Operational monitoring, backup/recovery and production hardening

---

Built as a hands-on Go backend engineering project. Feedback and contributions are welcome.
