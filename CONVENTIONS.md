# Project Conventions for URL Shortener

## Architecture
- Strictly follow Handler → Service → Storage separation.
- Use Fiber for HTTP handlers and middleware.
- Use pgx directly for PostgreSQL (no ORM).
- Use Redis for caching (cache-first) and rate limiting.
- Short codes are generated in internal/util with Base62 + retry logic.

## Coding Style
- Keep functions small and focused.
- Prefer explicit error handling.
- Add tests for new features (especially middleware and service logic).
- When adding rate limiting or similar cross-cutting features, implement as Fiber middleware.

## When modifying code
- Always check related files in the same layer first.
- Update relevant documentation if behavior changes.