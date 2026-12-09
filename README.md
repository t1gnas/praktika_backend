# praktika_backend

Go backend that stores reaction-test scores and serves a leaderboard.

## Requirements

- Go 1.27+
- Docker (for the local PostgreSQL)

## Run locally

1. Start PostgreSQL:

   ```sh
   docker compose up -d
   ```

2. Create your `.env` from the example and load it into your shell:

   ```sh
   cp .env.example .env
   set -a; source .env; set +a
   ```

3. Start the server:

   ```sh
   go run .
   ```

   Migrations run automatically on startup. The server listens on `PORT` (default `3000`).

## Database

- `docker compose stop` stops PostgreSQL and keeps the data.
- `docker compose down` removes the container and the data; the next `up` starts empty.
- Open a SQL prompt: `docker compose exec postgres psql -U praktika -d praktika`
