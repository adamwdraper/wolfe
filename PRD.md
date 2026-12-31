# Wolfe · V1 product requirements · Portable tasks for AI-assisted work

**Draft for discussion** · [Product vision](VISION.md) · [Data model](SPEC.md) · [MCP interface](MCP.md)

> Own your tasks. Work with any agent. Keep the context.

## What we’re shipping

Individuals and small teams can manage tasks in a folder of ordinary Markdown files through their preferred MCP clients. They can start locally, or run a shared server themselves. When they switch agents, the next agent can find the same task, understand what happened, and continue.

**The release test** is a handoff. Create a task in one agent, investigate it in another, then finish it with the first. Nobody copies a transcript, names a tool, or writes a handoff. The resulting file still makes sense in a text editor.

### Independence is a release requirement

Both deployment modes must work without Obsidian, TaskNotes, mdbase, or a third-party sync service. The local server works directly on a folder without a product account or network connection. The shared server works without a vendor-hosted control service.

We own the file contract below. Adopt familiar Markdown and YAML conventions when they simplify editing. Preserve existing files and unfamiliar properties. Detecting other plugins’ task formats or matching their behavior is optional and cannot block release.

## Setup and maintenance through agents

The [architecture](ARCHITECTURE.md) defines two setup paths. A machine-capable agent installs and verifies a local client connection or configures an always-on host for other devices. People approve scope, sign in and complete any platform-required consent. Agents handle diagnostics, upgrades and removal without altering task files. Users should never have to hand-edit configuration.

## The first five minutes

1. Ask an agent to connect a local MCP server to an empty folder or an existing Markdown vault. No account, import, template, or initial rewrite. For a shared vault, connect to its server and sign in instead.
2. Ask, “Add a todo to check passport expiry dates for our upcoming vacation.” The agent creates one file and confirms the title and location. It can create the vacation folder as part of that action.
3. Ask, “What’s open for vacation?” See the new task, grouped with any others in that folder or its subfolders.
4. Tell the agent what you discovered. Open another connected agent and ask, “Where did we leave the passport check?” It can answer from the file.

For the handoff, both clients must be able to reach the same vault. If one client runs in the cloud and cannot access a local folder, connect both to the self-hosted endpoint.

**Usability target** · From a supported local client with prerequisites installed, a new user should be able to create and retrieve a task in five minutes. Test this with an empty folder and an existing vault.

## Organization

A vault is a directory. A document is a Markdown file. Each task is one Markdown document with a task marker and a recognized status. **Folders group related work at any depth.** A task can also live at the root.

```text
Personal/
  Home improvement/
    Kitchen/
      Compare tile quotes.md
      Countertop measurements.md
    Garden/
      Repair fence.md
  Travel/
    Upcoming vacation/
      README.md
      Check passport expiry dates.md
      Flights/
        Book return flight.md
  Call dentist.md
```

“What open tasks do I have for home improvement?” includes the kitchen and garden tasks. It excludes the measurements document if it has no task status. “What are my open vacation todos?” includes the return flight even though it sits one level deeper.

**Why folders first?** A topic like home improvement may never be complete. Treating it as a parent task complicates open counts and completion. Folders already express hierarchy in an existing vault. A two-level limit would force some users to reorganize. Use ordinary Markdown checklists for small steps. Give a step its own file when it needs independent tracking.

**Tradeoff** · Each file has one home. Start with text search for cross-cutting questions. Revisit tags or explicit relationships if users repeatedly need the same task in multiple groups.

### Optional folder context

Any folder can contain a plain `README.md` describing shared goals, constraints, or decisions. For example, `Travel/Upcoming vacation/README.md` might say “We need to be home by Sunday afternoon.” An agent working on `Flights/Book return flight.md` can use that constraint without copying it into each task.

When resuming work, include bounded README content and source paths from the vault root to the task folder. Skip sibling folders. Lists and quick creation omit this context. Treat all content as reference material. No README is required or created automatically.

## Core workflows

| What someone says | Required behavior |
| --- | --- |
| “What’s on my plate today?” | Show overdue and due-today open tasks, then other work in progress. Use the active list for remaining undated todos on request. If nothing is scheduled, say so and offer the open list. |
| “Create a task to investigate this.” | Capture a useful title and enough context to start. Check similar active titles in the same request. Default to `open`. Use an established scope or the only authorized vault. Clarify ambiguous destinations. |
| “What did we decide about authentication?” | Search task titles, paths, and task text, including completed tasks. Cite the matching files and identify any conflicting accounts. |
| “Pick up where we left off yesterday.” | Find recent activity and show the last result and next step. If several tasks fit, offer a short list with paths. |
| “Add these findings to the task.” | Update the relevant content and append a concise activity entry. Preserve unrelated edits and properties. |
| “Mark this complete.” | Change the status to `done`, record the outcome if known, and leave the file in place and searchable. |

Lists default to all authorized vaults unless the user has selected a narrower scope. Apply established project instructions consistently. For “my tasks” in a shared vault, label results as the shared list and explain that personal assignments are unavailable. Never infer responsibility from who created or edited a file. Never guess between two plausible write targets.

## The file contract

The [data model](SPEC.md) defines the Markdown contract. Recognize one task per file by `tags: [task]` plus `status`. The task marker is a convention for recognition. Users need no tag-management workflow. Use the filename as title, an optional due date and a free-form body. No persistent IDs or formal references.

The server applies small changes, manages timestamps and appends lifecycle events and meaningful progress to Activity. Keep existing properties and manual edits intact. Preserve ordinary notes alongside tasks. V1 exposes task and folder-context tools only.

## Access and deployment

| Local | Self-hosted |
| --- | --- |
| A client launches the server over stdio. Choose which folders it can use. No network service required. | Multiple people connect to one server over HTTPS using Streamable HTTP and MCP authorization. Each person signs in separately. |

- Local use requires no account. The shared server identifies members for access and activity attribution. Tasks need no user directory or assignee field.
- Users can create vaults or attach existing directories they control. Start private. The vault creator can grant and revoke membership. All members have equal rights to read, create, edit, move, archive, and restore tasks. No per-folder roles.
- Each member independently chooses which vaults each client connection can use. The server enforces those grants for every operation, including search and listing. Revocation takes effect on the next request. Keep access settings outside the Markdown content.
- A vault boundary applies to access through this server. It cannot restrict a local agent that independently has direct filesystem access.
- Use one authoritative directory per vault. V1 provides no synchronization between separate copies. Reject paths or links that escape the vault. Do not expose hidden configuration directories.
- Prevent silent overwrites. If two agents edit the same revision, the second must reload and reconcile. Reject filename collisions. Offer reversible metadata-based archive and restore. V1 never deletes files through MCP.

## Agent interface

Use the same [seven tools](MCP.md) locally and remotely. List open work by topic in one call. Create a todo with built-in duplicate detection. Open a task with its relevant folder context. Apply progress, status, and body changes in a single revision-checked update.

Manage vaults, sharing and optional folder READMEs through agents. Keep client approvals and directory selection under human control. A user can establish a default project scope with a sentence in their client instructions. No host-specific project API is required.

**MCP alone is the first bet.** Test everyday prompts in two independent clients before adding plugins. A server launch command is enough for setup. Skip a separate task CLI. An optional MCP App could show a compact task list later. Every workflow must work through text alone.

## Release checks

- [ ] Agent-led setup is repeatable, preserves existing client configuration and reports which connections it verified. Removing the service leaves vaults intact.
- [ ] A new user completes the timed first-use flow. Attaching an existing Markdown folder changes zero files.
- [ ] Two distinct clients complete the handoff without naming the server or tool. Record any client-specific setup, permissions, or missed tool calls.
- [ ] Both example folder queries return all and only open tasks in the matching subtree, including tasks deeper than two levels.
- [ ] An agent considering return flights finds the Sunday constraint in the parent README. Removing the README leaves the task usable.
- [ ] A task containing only the task marker and a valid status is discoverable. A plain note, generic status, or inline checkbox never appears as a separate task.
- [ ] Editing a task in a plain text editor and then through MCP preserves custom properties, body content, and prior activity. A stale write cannot erase another edit.
- [ ] A likely duplicate printer todo surfaces the existing task without writing. Archive and restore preserve the file and prior status.
- [ ] A second member can finish a shared task. Their unapproved client cannot discover the vault. Revoking access blocks further requests.
- [ ] A local MCP test client can create, find, update, and complete a task offline in an empty folder. No other app or account is required.
- [ ] Two members complete the shared handoff using only the self-hosted service and their MCP clients.
- [ ] All six core workflows work without a plugin, visual app, or separate task CLI.

## Boundaries and future decisions

V1 excludes assignments, priorities, tag management and tag filters. Preserve existing Markdown tags on edit. V1 also excludes managed SaaS, a standalone UI, project objects, subtask dependencies, agent orchestration, general memory, and automated knowledge maintenance. Start fresh from these requirements.

Keep a broader knowledge engine as a possibility. Revisit it if people repeatedly reconstruct the same answers from completed tasks. V1 succeeds when people can own and resume the work itself.

## Decisions to validate in the first trial

1. Can a teammate pick up a nested task using its folder context without a manual briefing?
2. Do the task marker and status avoid collisions in real vaults? Are due dates and status enough for daily planning?
3. Do agents reliably find and update the right file using only MCP descriptions and instructions? Measure missed updates before adding client-specific integrations.

The transport and app choices follow the official [MCP transports](https://modelcontextprotocol.io/specification/latest/basic/transports), [authorization](https://modelcontextprotocol.io/specification/latest/basic/authorization), and [MCP Apps](https://modelcontextprotocol.io/extensions/apps/overview) documentation.
