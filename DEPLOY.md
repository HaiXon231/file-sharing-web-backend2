# Deployment & Rollback Guide

This document outlines the deployment process for `file-sharing-web-backend2` and provides steps for reverting changes in case of failure.

## Prerequisites
- Docker & Docker Compose installed on the host.
- PostgreSQL database available (or using the provided dockerized DB).
- `.env` file configured with required secrets:
  - `DATABASE_URL`: Connection string.
  - `JWT_SECRET_KEY`: Minimum 32 characters.
  - `CORS_ALLOWED_ORIGINS`: Comma separated domains.

## Deployment Steps (Staging / Production)

1. **Pull the latest changes:**
   ```bash
   git fetch origin
   git checkout main
   git pull origin main
   ```

2. **Build and spin up the containers:**
   ```bash
   docker-compose down
   docker-compose build
   docker-compose up -d
   ```

3. **Verify the deployment:**
   - The entrypoint script (`entrypoint.sh`) will automatically run database migrations (using `golang-migrate`) before the server starts.
   - Run a quick health check:
     ```bash
     curl -I http://localhost:8080/
     ```
   - Check container logs for any errors:
     ```bash
     docker-compose logs -f app
     ```

## Rollback Plan

If a deployment introduces critical bugs or service interruption, follow these steps to rollback to the previous stable release.

1. **Identify the last stable commit/tag:**
   ```bash
   git log --oneline
   ```

2. **Revert the codebase:**
   ```bash
   git checkout <LAST_STABLE_COMMIT_HASH>
   ```

3. **Downgrade the Database (if necessary):**
   If the faulty deployment included database schema changes (`up.sql`), you must run the corresponding `down.sql` migrations to revert the schema.
   
   *Note: Database downgrades should be handled with caution to avoid data loss.*
   ```bash
   # Enter the app container or run migrate manually
   migrate -path internal/infrastructure/database -database "$DATABASE_URL" down 1
   ```

4. **Rebuild and restart the stable containers:**
   ```bash
   docker-compose down
   docker-compose build
   docker-compose up -d
   ```

5. **Verify the rollback:**
   Check the logs and ensure the application is functioning correctly.
