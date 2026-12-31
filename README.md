# Wolfe

**Own your tasks. Work with any agent. Keep the context.**

Wolfe is a planned open-source MCP server for managing tasks across AI agents. Each task lives in a Markdown file you control. A vault is an ordinary directory you choose to share with an agent.

## How it should feel

Ask one agent to investigate a login bug. It records what it tried and the question it couldn’t answer. Open a different agent and ask, “Where did we leave the login bug?” It can pick up the investigation from the same task. When the fix ships, you can still open the file in any text editor and see why it worked.

## Project status

Wolfe is in design. There’s no installer or runnable server yet. The first milestone is a local handoff between two MCP clients using one folder. The same executable will later serve multiple devices from a machine you control.

## Design documents

- [Vision](VISION.md) describes the problem Wolfe aims to solve.
- [Product requirements](PRD.md) define the V1 workflows and release checks.
- [Data model](SPEC.md) describes how tasks are stored and edited.
- [MCP interface](MCP.md) defines the tools agents will use.
- [Architecture](ARCHITECTURE.md) covers installation, local use and self-hosting.
