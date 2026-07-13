# Root task runner for the monorepo.
# Install just: https://github.com/casey/just
# Run `just` with no args to list recipes.

set windows-shell := ["cmd.exe", "/c"]

default:
    @just --list

# --- infra ---

up:
    docker compose up -d

down:
    docker compose down

reset-db:
    docker compose down -v
    docker compose up -d

logs:
    docker compose logs -f

# --- firewall (Go) ---

firewall-run:
    cd firewall && go run ./cmd

firewall-test:
    cd firewall && go test ./...

firewall-seed:
    cd firewall && go run ./cmd/seed

# --- guardrail (Go) ---

guardrail-run:
    cd guardrail && go run ./cmd

guardrail-test:
    cd guardrail && go test ./...

# --- memory (Python) ---

memory-install:
    cd memory && uv sync

memory-test:
    cd memory && uv run pytest

# --- eval-harness (Python) ---

eval-install:
    cd eval-harness && uv sync

eval-run dataset pipeline:
    cd eval-harness && uv run python -m src.run_eval --dataset {{dataset}} --pipeline {{pipeline}}

eval-test:
    cd eval-harness && uv run pytest
