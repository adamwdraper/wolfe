# TaskNotes and our V1

Research snapshot, 28 December 2026 · [PRD](../PRD.md) · Documentation review only

## Decision

Evaluate TaskNotes compatibility before finalizing our file format. TaskNotes already offers both one-file-per-task storage and agent access. The strongest reason to build a separate product would be a simpler way to resume work across agents directly from an ordinary directory, locally or on a server the user runs.

## Adoption signals

The [plugin repository](https://github.com/callumalpass/tasknotes) showed roughly 2,400 stars and 265 forks. The [Obsidian plugin directory](https://community.obsidian.md/plugins/tasknotes) displayed 3M downloads. These figures show interest in the plugin. They do not establish how many people use it today, use MCP, or would pay for a separate product.

## Three ways to work with the files

| Route | What it does | Dependency |
| --- | --- | --- |
| TaskNotes plugin | Built-in MCP at `/mcp` covers task queries, creation, edits, status, archiving, time tracking, and calendars. | Local Obsidian must be open. Token required. [Release notes](https://tasknotes.dev/releases/4.3.3/) · [Authentication](https://tasknotes.dev/HTTP_API/) |
| mdbase MCP | Remote Streamable HTTP endpoint with OAuth and per-collection grants. The service can reach tasks with Obsidian closed. | The documented hosted setup uses mdbase Connect. Private collections need an online device holding the data. [TaskNotes integration](https://tasknotes.dev/guides/tasknotes-app/) · [Setup](https://mdbase.dev/apps/mcp/) · [Availability](https://mdbase.dev/support/) |
| mdbase-tasknotes CLI | Standalone terminal access to files without Obsidian. | Separate CLI, useful as a comparison for direct folder access. [CLI documentation](https://tasknotes.dev/obsidian/obsidian-cli/) |

[Collection sharing](https://mdbase.dev/apps/editor/sharing/) already covers invitations and view or edit access. The [gateway source](https://github.com/mdbase-dev/mdbase-connect/blob/main/docs/mcp-gateway.md) describes a separate deployment with its own database. We have not verified an equivalent single-server setup pointed directly at a plain folder. A public repository alone does not settle the deployment question.

## File compatibility

TaskNotes publishes a [format specification](https://github.com/callumalpass/tasknotes-spec/blob/main/00-overview.md) and [configuration defaults](https://tasknotes.dev/developers/specification/09-configuration/). Its default detection uses the task tag in frontmatter or the body. Users can instead select a property/value pair and remap fields. [Existing vault guidance](https://tasknotes.dev/obsidian/getting-started/existing-vault/)

| Our draft | TaskNotes defaults | Consequence |
| --- | --- | --- |
| Recognize `task_status` | Recognize `#task`, read `status` | Our files would not automatically appear as tasks. A marker tag need not imply a tag-management feature. |
| `todo`, `in_progress`, `done` | `open`, `in-progress`, `done` | Straightforward mapping. |
| `cancelled` | Default set includes `none`, no cancellation state | Keep cancellation distinct. Never silently turn a cancelled task into an open one. |
| Filename, due date, free-form Markdown | Similar defaults | Verify edits preserve links, custom properties and activity across both tools. |

A document with an inline checkbox tagged `#task` is a particularly important test. The tag may describe one line while the rest of the document contains meeting notes. Preview ambiguous matches before adopting a detection rule across an existing vault.

## Trial before implementation

Use a disposable vault with an ordinary note, a tagged checklist, a handwritten task, a completed task, a cancelled task and a nested vacation folder with a README.

1. Create a task in TaskNotes. Have a second client add findings to its body. Reopen it and compare the file. Check unrelated properties, activity, and status.
2. Run the PRD handoff using ordinary language in two clients. Record missed tool calls, lost context, and setup steps. Check whether the agent finds the parent README without prompting.
3. Repeat with Obsidian closed. Record which components must be online, what requires a hosted account, and whether another member can grant and revoke their own agent’s access.
4. Decide whether the remaining gap warrants a new server, a small adapter, or simply documented setup. Do not commit to full compatibility until the round trip passes.
