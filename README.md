<div align="center">

# 🔐 GoAuth

**A containerized authentication REST API built with Go**

JWT-based authentication · PostgreSQL persistence · Redis-backed sessions · Rate limiting · Docker · GitHub Actions · AWS EC2

![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
![CI](https://img.shields.io/badge/CI-GitHub_Actions-2088FF?logo=githubactions&logoColor=white)

[Explore the code](https://github.com/muhammadasad70/GoAuth) · [CI workflows](https://github.com/muhammadasad70/GoAuth/actions) · [Container package](https://github.com/muhammadasad70/GoAuth/pkgs/container/goauth)

</div>

## Overview

GoAuth is a backend-focused authentication service demonstrating how to build and operate a Go REST API with persistent user data, JWT-based access control, Redis-backed session management, and containerized infrastructure. It also includes automated CI checks and container-image publishing.

This is a **portfolio/learning project**, not a security-audited drop-in authentication product.

## Features

- **User registration and login** with securely hashed passwords.
- **JWT access-token authentication** for protected routes.
- **Redis-backed session management** and authenticated logout.
- **Redis-based request rate limiting** for registration and login.
- **PostgreSQL persistence** and versioned SQL migrations.
- **Layered Go codebase** separating HTTP handlers, business logic, repositories, middleware, and infrastructure.
- **Docker Compose** services for the API, PostgreSQL, and Redis.
- **GitHub Actions CI** for building, vetting, and testing Go code, plus publishing a Docker image to GitHub Container Registry (GHCR).
- **AWS EC2 deployment** using Docker Compose.

## Architecture

```mermaid
flowchart TD
    C[API Client] -->|HTTP / JSON| A[Go API · net/http]
    A --> H[Handlers & Middleware]
    H --> S[Authentication Service]
    S --> P[(PostgreSQL 16 · Users)]
    S --> R[(Redis 7 · Sessions)]
    H --> L[(Redis 7 · Rate Limits)]
```

The application uses the Go standard library's `net/http` router. Database access uses `pgx`, JWTs use `golang-jwt/jwt/v5`, and Redis access uses `go-redis`.

## Tech Stack

| Layer | Technology |
| --- | --- |
| Language & HTTP | Go, `net/http` |
| Database | PostgreSQL 16, `pgx/v5` |
| Cache / Sessions / Rate limiting | Redis 7, `go-redis/v9` |
| Authentication | JWT, bcrypt |
| Containerization | Docker, Docker Compose |
| CI & Registry | GitHub Actions, GitHub Container Registry |
| Hosting | AWS EC2 |

## API Endpoints

| Method | Route | Purpose | Authentication |
| --- | --- | --- | --- |
| `GET` | `/health` | Health check | No |
| `POST` | `/register` | Create a user account | No |
| `POST` | `/login` | Authenticate a user | No |
| `GET` | `/profile` | Get an authenticated profile | Bearer token |
| `POST` | `/logout` | End the authenticated session | Bearer token |

The register and login endpoints have Redis-backed rate limits; see [`cmd/api/main.go`](./cmd/api/main.go) for the current configuration and routes.

## Run Locally

**Prerequisites:** Docker with Docker Compose (or Go 1.26+ if running the API outside Docker).

1. Clone this repository:

   ```bash
   git clone https://github.com/muhammadasad70/GoAuth.git
   cd GoAuth
   ```

2. Create a local environment file using `.env.example`:

   ```bash
   cp .env.example .env
   ```

   Set `DB_PASSWORD` to a local PostgreSQL password and `JWT_SECRET` to a **random value of at least 32 bytes**. You can generate a suitable secret with `openssl rand -hex 32`.

3. Start infrastructure:

   ```bash
   docker compose up -d db redis
   ```

4. Apply database migrations:

   ```bash
   docker compose --profile tools run --rm migrate
   ```

5. Build and start the API:

   ```bash
   docker compose up --build -d api
   ```

6. Check the service:

   ```bash
   curl http://localhost:8080/health
   ```

> **Note for maintainers:** Before publishing these commands as a verified quick start, correct the `migrate` service's self-referential `depends_on` entry in `compose.yaml` and run them from a clean checkout. At present, `migrate` incorrectly lists itself as a dependency.

Stop the local stack with `docker compose down`. To keep your database data, **do not** use `-v`.

## Run Checks

```bash
go test ./...
go vet ./...
go build ./cmd/api
```

## CI and Container Publishing

GitHub Actions runs build, vet, and test checks. The container image is published to GitHub Container Registry:

```text
ghcr.io/muhammadasad70/goauth:latest
```

See [Actions](https://github.com/muhammadasad70/GoAuth/actions) for workflow runs. Publishing a container image does **not** automatically imply continuous deployment to AWS.

## Deployment Note

GoAuth has been deployed on an AWS EC2 instance with Docker Compose, PostgreSQL, and Redis. **There is currently no public HTTPS demo URL advertised here**; the API should not be exposed publicly until HTTPS, appropriate network rules, and production secrets have been verified.

## Security Notes

- Never commit `.env`, passwords, JWT secrets, private SSH keys, or real user data.
- Generate fresh secrets per environment; keep production values outside Git.
- Use HTTPS before transmitting credentials or bearer tokens over the public internet.
- Review authentication, session invalidation, rate limiting, and deployment settings before production use.

## Project Structure

```text
GoAuth/
├── .github/workflows/   # CI workflows
├── cmd/api/             # Application entry point
├── internal/            # Application packages
├── migrations/          # SQL migrations
├── Dockerfile           # Multi-stage API image build
├── compose.yaml         # Local infrastructure stack
├── go.mod
└── README.md
```

## Author

Developed by [Muhammad Asad](https://github.com/muhammadasad70) as a hands-on Go backend engineering project.
