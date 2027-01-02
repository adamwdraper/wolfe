# Wolfe

**Own your tasks. Work with any agent. Keep the context.**

Wolfe is a local MCP server for managing tasks across AI agents. Each task lives in a Markdown file you control. A vault is an ordinary directory you choose to share with an agent.

## How it should feel

Ask one agent to investigate a login bug. It records what it tried and the question it couldn’t answer. Open a different agent and ask, “Where did we leave the login bug?” It can pick up the investigation from the same task. When the fix ships, you can still open the file in any text editor and see why it worked.

## Try the local MVP

Wolfe runs over stdio. An agent with shell access can build it from this checkout using the Go version in [go.mod](go.mod) and register it with a compatible MCP client. The built executable runs without Go. Start with a disposable vault.

```sh
go build -o bin/wolfe .
mkdir -p "$HOME/Documents/Wolfe-Trial"
codex mcp add wolfe -- "$PWD/bin/wolfe" -vault "Trial=$HOME/Documents/Wolfe-Trial"
```

For Claude Code on the same machine, register the same folder.

```sh
claude mcp add --transport stdio wolfe -- "$PWD/bin/wolfe" -vault "Trial=$HOME/Documents/Wolfe-Trial"
```

Start a new session and ask “Add a todo to book flights under Travel/Vacation.” In the other client, ask “What’s still open for vacation?” Both clients read and write the same Markdown. Repeat the `-vault Name=/absolute/path` flag for other approved directories. Use `-timezone America/New_York` or another IANA zone for calendar dates. The default is UTC.

Only grant folders you want that client to read and edit. Keep backups. Use local storage with hard-link support. Wolfe coordinates its own writers and rejects stale revisions. An external editor can still race a save. Renames create the destination before removing the old file, so interruption can leave both copies.

Six tools are implemented locally. They cover task discovery, reading, creation, updates, folder browsing and README editing. Vault registration uses launch flags. Runtime vault administration, remote hosting, account sharing and automated installers are still planned.

## Developer checks

```sh
go test ./...
go vet ./...
go test -bench BenchmarkList -benchtime=5x .
python3 smoke.py bin/wolfe
```

The smoke test starts two real MCP processes against a temporary directory and checks the handoff, conflict handling and archive lifecycle. It needs only the Python standard library and the executable built above.

## Design documents

- [Vision](VISION.md) describes the problem Wolfe aims to solve.
- [Product requirements](PRD.md) define the V1 workflows and release checks.
- [Data model](SPEC.md) describes how tasks are stored and edited.
- [MCP interface](MCP.md) defines the tools agents will use.
- [Architecture](ARCHITECTURE.md) covers installation, local use and self-hosting.
