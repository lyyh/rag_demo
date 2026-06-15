# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Status

This is a new, empty project intended as a **RAG (Retrieval-Augmented Generation) demo**. No source files, build configuration, or dependencies have been set up yet.

## Quick Start (to be filled in once scaffolding is chosen)

- **Setup dependencies**: [TBD]
- **Run the app**: [TBD]
- **Run tests**: [TBD]
- **Run a single test**: [TBD]
- **Lint / format**: [TBD]

## Naming Conventions (to adopt when writing code)

- Stick to a single language/framework consistent with the chosen RAG stack.
- Use descriptive, intention-revealing names for modules (e.g., `ingestion/`, `retrieval/`, `generation/`, `evaluation/`).
- Keep configuration in a `config/` or top-level YAML/TOML file.

## Environment

- Python projects should use `pyproject.toml` (not `setup.py` unless needed) and `uv` or `pip` for dependency management.
- Node projects should use `package.json` with `npm` or `pnpm`.
- Environment variables or secrets go in `.env` (never committed); reference them in `.env.example`.
