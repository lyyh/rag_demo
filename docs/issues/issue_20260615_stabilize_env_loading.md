# Stabilize backend model service env loading

Labels: `ready-for-agent`, `bug`

## Parent

`docs/bugs/bug_20260615.md`

## What to build

Make backend configuration loading stable so the server can read model service credentials from `backend/.env` regardless of whether it is started from the repository root, the backend directory, or the server entrypoint directory. After this slice, operator question answering, conversation crystallization, and Markdown document ingestion should no longer fail with missing DeepSeek or DashScope API key errors when those keys are present in `backend/.env`.

The fix must keep real environment variables higher priority than `.env` files, keep existing fallback defaults for local development, and avoid introducing a new configuration framework.

## Acceptance criteria

- [ ] Starting the backend from the repository root can read `DEEPSEEK_API_KEY` and `DASHSCOPE_API_KEY` from `backend/.env`.
- [ ] Starting the backend from `backend/` can read the same keys from the local `.env`.
- [ ] Existing process environment variables are not overwritten by values from `.env` files.
- [ ] Missing model service keys are surfaced with clear startup diagnostics or logs, without blocking server startup.
- [ ] Backend tests cover configuration loading from the supported working directories and environment variable precedence.
- [ ] Existing backend tests pass.

## Blocked by

None - can start immediately.
