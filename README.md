# agent-memory

Lightweight, file-first memory system for AI agents.

No databases. No frameworks. Just a single binary and local JSON files.

## Why?

Existing agent memory solutions (Mem0, Letta, Zep) are powerful but heavy — they need vector databases, graph databases, or running servers. **agent-memory** is for the other end: a single agent running locally that needs structured, persistent memory without the complexity.

## Install

```bash
go install github.com/neo-7x/agent-memory@latest
```

## Usage

```bash
# Add facts
agent-memory add user.name "Jeff" --tags user
agent-memory add user.timezone "UTC+8" --tags user,config
agent-memory add server.ip "192.168.52.126" --tags infra

# Retrieve
agent-memory get user.name

# List (optionally filter by tag)
agent-memory list
agent-memory list --tag infra

# Search (case-insensitive, matches key and value)
agent-memory search jeff

# Delete
agent-memory rm user.name
```

## Storage

Facts are stored as a JSON file in `~/.agent-memory/facts.json` (override with `AGENT_MEMORY_DIR`).

## Roadmap

- [x] **Phase 1**: Facts CRUD + CLI + JSON storage
- [ ] **Phase 2**: Event memory (timestamped logs with tags)
- [ ] **Phase 3**: Semantic memory with decay/forgetting
- [ ] **Phase 4**: HTTP API + integrations

## License

MIT
