-- Runs once when the postgres container is first created.
-- Each project gets its own schema so the four layers stay isolated
-- even though they share one Postgres instance during local dev.

CREATE EXTENSION IF NOT EXISTS vector;

CREATE SCHEMA IF NOT EXISTS firewall;
CREATE SCHEMA IF NOT EXISTS guardrail;
CREATE SCHEMA IF NOT EXISTS memory;
CREATE SCHEMA IF NOT EXISTS eval_harness;

-- eval_harness: run tracking + scored results
CREATE TABLE IF NOT EXISTS eval_harness.runs (
    id            SERIAL PRIMARY KEY,
    run_label     TEXT NOT NULL,
    dataset_name  TEXT NOT NULL,
    pipeline_name TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    notes         TEXT
);

CREATE TABLE IF NOT EXISTS eval_harness.results (
    id              SERIAL PRIMARY KEY,
    run_id          INTEGER NOT NULL REFERENCES eval_harness.runs(id) ON DELETE CASCADE,
    query_id        TEXT NOT NULL,
    query_text      TEXT NOT NULL,
    expected_answer TEXT,
    actual_answer   TEXT,
    score           NUMERIC,
    judge_rationale TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- memory: episodic + semantic store scaffolding (LangGraph checkpointer
-- will manage its own tables separately when pointed at this DB;
-- this table is for your own semantic-memory experiments layered on top)
CREATE TABLE IF NOT EXISTS memory.semantic_notes (
    id          SERIAL PRIMARY KEY,
    agent_id    TEXT NOT NULL,
    content     TEXT NOT NULL,
    embedding   vector(1536),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ
);

-- firewall: request-level audit log
CREATE TABLE IF NOT EXISTS firewall.request_log (
    id           SERIAL PRIMARY KEY,
    request_id   TEXT NOT NULL,
    raw_input    TEXT NOT NULL,
    verdict      TEXT NOT NULL, -- 'allow' | 'block' | 'flag'
    reason       TEXT,
    latency_ms   INTEGER,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- firewall v1: known jailbreak/injection examples, embedded once,
-- compared against incoming requests via cosine distance.
CREATE TABLE IF NOT EXISTS firewall.jailbreak_examples (
    id          SERIAL PRIMARY KEY,
    text        TEXT NOT NULL,
    embedding   vector(1536),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS jailbreak_examples_embedding_idx
    ON firewall.jailbreak_examples
    USING hnsw (embedding vector_cosine_ops);

-- guardrail: output-side audit log
CREATE TABLE IF NOT EXISTS guardrail.response_log (
    id           SERIAL PRIMARY KEY,
    request_id   TEXT NOT NULL,
    raw_output   TEXT NOT NULL,
    verdict      TEXT NOT NULL, -- 'allow' | 'block' | 'flag'
    reason       TEXT,
    latency_ms   INTEGER,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
