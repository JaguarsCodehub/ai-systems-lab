# ai-systems-lab

Four AI infra layers, I am building in phases, currently focusing on LLM Firewall only - other folders are just scaffolded with placeholders as I wanted to keep everything under one mono repo

| Project | Language | Purpose |
|---|---|---|
| `firewall/` | Go | Input-side: prompt injection / jailbreak detection before the LLM sees the request |
| `guardrail/` | Go | Output-side: schema validation, groundedness checks, tool-call policy enforcement |
| `memory/` | Python | Agent memory on LangGraph checkpoint/store abstractions, with eviction + summarization policy on top |
| `eval-harness/` | Python | Golden-dataset eval runner with LLM-as-judge scoring, used to grade every other layer |

## Layout

```
ai-systems-lab/
├── firewall/       Go module, own go.mod
├── guardrail/       Go module, own go.mod
├── memory/          Python package, own pyproject.toml
├── eval-harness/    Python package, own pyproject.toml
├── shared/
│   ├── schemas/     wire-format contracts shared across services
│   └── docker/      init.sql for local Postgres
├── docker-compose.yml
└── justfile         root task runner (see below)
```

