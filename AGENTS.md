# Repository Guidelines

## Project Structure & Module Organization

This repository is a new RAG (Retrieval-Augmented Generation) demo. Source code has not been scaffolded yet. When implementation begins, keep the layout explicit and domain-oriented:

- `src/` for application code.
- `tests/` for automated tests.
- `config/` for non-secret runtime configuration.
- `.env.example` for documented environment variables.
- Suggested RAG modules: `ingestion/`, `retrieval/`, `generation/`, and `evaluation/`.

Avoid mixing experiments with production paths. If prototypes are useful, place them under `experiments/` and promote only stable code into `src/`.

## Build, Test, and Development Commands

No build system or dependency manager is configured yet. Add commands here as soon as the stack is chosen.

For a Python stack, prefer:

- `uv sync` or `pip install -e .` to install dependencies.
- `pytest` to run the test suite.
- `ruff check .` and `ruff format .` for linting and formatting.

For a Node stack, prefer:

- `npm install` or `pnpm install` to install dependencies.
- `npm test` to run tests.
- `npm run lint` and `npm run format` for quality checks.

## Coding Style & Naming Conventions

Use descriptive, intention-revealing names. Prefer module names that match the RAG workflow, such as `document_loader`, `chunker`, `embedder`, `retriever`, `reranker`, and `answer_generator`.

Keep configuration separate from code. Secrets must live in `.env` and must not be committed. Commit `.env.example` when new variables are required.

## Testing Guidelines

Add tests alongside the first real implementation. Tests should cover document ingestion, chunking, retrieval quality, prompt assembly, and failure cases such as missing documents or unavailable model providers.

Use clear test names that describe behavior, for example `test_retriever_returns_relevant_chunks`. Keep small fixtures in `tests/fixtures/`.

## Commit & Pull Request Guidelines

There is no existing commit history, so no repository-specific convention has been established. Use concise imperative commits such as `Add ingestion pipeline` or `Configure pytest`.

For pull requests, include the purpose, key changes, test results, and any setup or environment changes. Link related issues when they exist.

## Agent-Specific Instructions

Before making changes, inspect `CLAUDE.md` and this file. Prefer small, reviewable edits. Do not introduce a framework, model provider, vector database, or agent orchestration layer without documenting the choice and tradeoffs.
