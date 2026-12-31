# Wolfe · Architecture · One task engine, two ways to connect

Draft decision record · [Vision](VISION.md) · [PRD](PRD.md) · [Files](SPEC.md) · [Tools](MCP.md)

**The agent does the work from installation through daily use and maintenance.** People choose what to share, approve access and sign in when required. The agent should be able to finish setup without asking anyone to edit JSON, register a service manually or learn terminal commands.

## Project identity

Use [adamwdraper/wolfe](https://github.com/adamwdraper/wolfe) for source and releases, `github.com/adamwdraper/wolfe` for the Go module, and `wolfe` for the executable and MCP server name. The proposed MCP Registry identifier is `io.github.adamwdraper/wolfe`.

## Decisions

| Area | V1 choice | Why |
| --- | --- | --- |
| Runtime | Go with the [official MCP SDK](https://github.com/modelcontextprotocol/go-sdk) | Ship native executables for macOS, Windows and Linux. A user needs no compiler, package manager or language runtime. |
| Local | Client launches the executable over stdio | No login, listening port or permanent service. Each compatible harness can launch its own process. |
| Shared | Same executable runs continuously as an OS service with Streamable HTTP | A Mac mini or another host keeps one authoritative folder available to multiple devices. |
| Storage | Plain Markdown, request-time scans | No startup crawl, index, file watcher, sync engine or database for tasks. External edits are visible on subsequent reads. |
| Distribution | Open source, versioned release binaries with signed checksums, macOS signing and notarization, Windows signing | An agent can install and verify a known build. Offer the same binary in an optional container for existing container hosts. |
| Access | Local folder approval, remote browser sign-in and per-client vault consent | Keep all network and account setup out of local use. |

Go and Rust both suit native distribution. I prefer Go for a small team doing mostly filesystem and HTTP work. TypeScript and Python remain viable, with more packaging decisions for a runtime-free install. This is an engineering judgment. No language performance comparison has been run.

## Getting started through an agent

Publish a short, versioned setup guide at a stable address. A machine-capable agent follows it before our tools exist. The installed executable provides setup, diagnostics, upgrade and removal operations with machine-readable outcomes. These operations are for installation and recovery. Task operations remain in the seven [MCP tools](MCP.md).

1. Detect OS, architecture, available MCP clients, current installation, folder grants and whether a service already owns the requested folder. Ask only for missing choices that affect scope or exposure.
2. Download and verify the release for this machine. Install per user by default. Preserve unrelated client settings. Register once, even if setup runs again.
3. Verify tools through the actual connection. Run a create, list, update and archive test in an isolated scratch directory. On the real folder verify scope with a read only. Report what works, any remaining approvals and how to undo setup.
4. On upgrade, preserve the previous version and settings until checks pass. On removal unregister the client or service and preserve every vault. Diagnostics redact tokens, paths and content by default.

A chat-only host cannot install software on an unseen computer. Start on the machine holding the files with a capable agent. A client may require a reload or a user-approved connection. Never claim a remote handoff succeeded based solely on a local health check.

### One computer

> Set up tasks in my Documents/Tasks folder for Codex and Claude Code on this Mac.

Register the same absolute binary path with each chosen client and a private local profile granting only approved folders. Capture the user's destination as an absolute directory during setup. Never inherit a client’s working directory as the vault. Use each client's native registration mechanism. Codex supports a launch command and URL via `codex mcp add --help`. [Claude Code](https://code.claude.com/docs/en/mcp) also accepts local commands and remote URLs.

A client that can only connect over a network needs a reachable service even for one person. Choose the mode by where the client actually runs.

### Mac mini serving multiple devices

> Set this Mac mini up so I can manage my tasks from my laptop and other devices.

1. Detect existing local vaults. Reuse the directory in place. Install a persistent service with restart and startup checks. Use launchd on macOS, systemd on Linux and a Windows service on Windows. Check disk permissions, sleep behavior and availability after reboot. Explain any dependency on login or disk unlock.
2. Start on loopback. Prefer an existing private network and trusted HTTPS endpoint when all clients can reach it. Otherwise offer an approved HTTPS route through an existing reverse proxy or tunnel. Confirm who can reach the endpoint before opening access. Never open a router port automatically.
3. Establish owner identity locally, approve vaults and register each client using the service URL. Repoint existing clients on the host where appropriate. Never require a second copy of the vault. Manage membership through manage_vault after setup.
4. Verify from a second device that the intended account sees the same task and a revoked connection loses access. If the agent cannot reach the second device, provide a connection link and report verification pending. The Mac must be awake and reachable.

Cloud clients need a route from their network. OpenAI documents an HTTPS endpoint or Secure MCP Tunnel for supported workspaces, with custom MCP access on ChatGPT web and workspace-specific permissions. Do not promise native mobile support. [ChatGPT connection requirements](https://help.openai.com/en/articles/12584461-connecting-custom-mcp-servers-in-chatgpt)

## Remote identity and authorization

Use the [MCP authorization flow](https://modelcontextprotocol.io/specification/latest/basic/authorization) with a maintained OAuth implementation. Favor a bundled browser sign-in flow, passkeys for personal servers and existing identity providers when already configured. No vendor account should be necessary. First-owner enrollment requires a short-lived, one-use local approval. Keep credentials out of chat and vaults.

The MCP endpoint validates issuer, audience, expiry and permissions. Use authorization code with PKCE, protected resource metadata and supported client registration. Each grant is limited to a person, client, vault and allowed actions. Check current membership and grants on every request. Store remote accounts and revocable grant state in a private embedded SQLite file outside the vault. Include this state in protected server backups. Local mode never needs it. Losing the grant store must deny access until recovery.

**Implementation gate** · The Go SDK provides OAuth building blocks. Select and test a maintained authorization component with two clients before committing to bundled sign-in. If necessary, use a separate self-hostable authorization service. Confirm registration, reload, revocation and recovery before enabling public access.

## Request path

Both transports share the same tool handlers, validation, vault access checks, task operations and Markdown reader/writer. A tool receives only authorized directory handles. Keep host registration, OS service management and OAuth outside the task engine.

- **List.** Resolve the folder first. For a topic, walk directory names to disambiguate before opening files. Enumerate only matching subtrees. Read through the frontmatter delimiter, skip unrelated notes, apply filters and retain the requested result page. Read bodies for text search. Keep full-file hashing for returned revisions off the common scan path by computing it only for page results. Recheck filters on changed results.
- **Open.** Read one task and bounded ancestor context. Treat all retrieved Markdown as user content. No automatic execution of instructions found there.
- **Create.** Check similar titles and collisions inside the destination scope. Recheck under a cross-process vault write lock before a create-without-overwrite operation.
- **Change.** Acquire the same native OS lock across cooperating clients, verify content revision, apply one structured update and replace via a same-directory temporary file. Use platform-specific no-overwrite moves. Keep locks outside vaults, keyed by the resolved root. Verify crash recovery and external edit behavior on all platforms. Uncoordinated editors can race a write. Avoid shared network filesystems for concurrent writers.
- **Filesystem boundary.** Use [Go rooted filesystem operations](https://go.dev/blog/osroot/) plus the stricter hidden-file, symlink and hard-link checks in the file spec. Keep application settings, locks, grants and secrets outside task folders.

## Speed and evidence

Optimize for 10,000 documents and test up to 100,000. Start with no index or cache between requests. Measure startup, tool time, call count, bytes returned and end-to-end agent time separately. The proposed target is a warm first page of 25 scoped active tasks under 200 ms at p95 on a documented local machine.

A preliminary filesystem probe on this Apple Silicon Mac used 100 folders of 100 synthetic 1 KiB files. A Python loop enumerated entries, opened each file, read 1 KiB, checked a byte substring and closed it. After one warm-up, 20 passes gave the following times.

| Files scanned | Median | p95 |
| ---: | ---: | ---: |
| 100 | 0.6 ms | 0.7 ms |
| 1,000 | 6.8 ms | 7.0 ms |
| 10,000 | 86.0 ms | 91.8 ms |

This measures warm directory and file access only. It excludes YAML parsing, authorization, sorting, revisions, MCP and model time. Do not extrapolate a 100,000-file guarantee. Benchmark real Go tool calls for narrow and vault-wide queries, duplicates and full-text search. If the target is missed, profile first, try bounded parallel reads, then evaluate a disposable in-memory metadata cache with external-edit tests. Keep persistent indexing out until measured need warrants it.

## Build order

1. Implement local setup and the four task tools. Test a fresh install and handoff between two clients on the same folder. Measure real scans before optimizing.
2. Complete folder and vault tools, cross-process safety and signed releases for all platforms. In parallel with local trials, validate remote OAuth interoperability on a disposable test vault.
3. Ship self-hosted service setup, consent, membership, revocation and recovery. Test a Mac mini reboot, a second device and a second member. Both modes must pass the [PRD release checks](PRD.md#release-checks).
