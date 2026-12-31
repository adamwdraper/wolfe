# Wolfe · V1 MCP interface

Draft for review · [Data model](SPEC.md) · [PRD](PRD.md)

**Optimize for the common request.** A scoped list, a new todo and a task opened by location each take one tool call in the ordinary case. A status change from a fresh list result also takes one call. These are design targets. Measure actual agent behavior separately.

## Instructions for agents

Use these tools when someone asks about todos, progress, deadlines or work left to do. Use list_tasks directly without first listing vaults. For new work, call create_task directly. It checks for similar work before writing. Use get_task when resuming a task. Record findings and changes together. Never ask people to supply file paths or revisions. Show enough of the vault and folder to disambiguate similar titles.

### Carrying scope between clients

A project in the host can establish a default vault and folder using ordinary project instructions. The same sentence can go in a chat or workspace instruction file.

> For this project, keep task searches and new tasks in Personal under Travel/Upcoming vacation, including subfolders. Ask before working outside it.

If established, pass that scope on every call. An explicit user instruction can change it. When no folder was specified in a new-task request, use the established folder or the vault root. For an explicitly named new folder, pass its relative path. Never assume the host exposes project identity. A project name grants no access. Configure a restricted client connection when isolation must be enforced. Never store a global “current project” shared between chats.

- Without a chosen scope, reads span all vaults authorized for this connection. Label results by vault. For private and shared results, never copy details from one vault into another without user direction.
- A new task needs one destination. Use the requested or established vault, otherwise the sole authorized vault. With multiple plausible destinations ask once. Within it use the requested folder, project default or root, in that order.
- Editing an existing task always uses the exact target returned by a prior result. Ask when several tasks fit. Keep the shared list visibly labeled. V1 has no assignees.

## Wire conventions

Use the same [MCP tools](https://modelcontextprotocol.io/specification/latest/server/tools) over local stdio and self-hosted Streamable HTTP. Inputs are JSON objects. Below, ? marks optional fields. Reject unknown keys. Strings are nonempty unless explicitly allowed. Return result objects in structuredContent with a serialized text fallback. For tool errors set isError and return `{code,message,retryable,details?}`. Do not include absolute paths.

- `vault` is the authorized name. `folder` is an exact vault-relative directory using /, with "" denoting root. `target` is an object containing vault and relative Markdown path. Agents pass it back unchanged.
- A task summary contains target, title, status, due (date or null), archived (boolean), revision (opaque string) and modified (UTC timestamp). For external edits use the later of dateModified and file modification time.
- Use `timezone` (IANA name) for calendar operations. Default to the configured user zone, otherwise UTC. Return the effective zone on date-based queries.
- Read results are scoped to current grants. Never reveal unauthorized vault names, counts or matching titles. Treat missing and inaccessible targets identically.

## Four everyday tools

### list_tasks

Find tasks by topic, status, deadline or text. Return compact summaries without bodies, logs or READMEs.

| Optional argument | Meaning |
| --- | --- |
| vault, folder | Limit to one vault or its subtree. An exact folder requires vault. |
| topic | Match a folder name anywhere within the allowed scope. |
| query | Case-insensitive substring of title, path, or body including history. Include a matching excerpt up to 160 characters for body hits. |
| status | `active` (default, open and in-progress), `all`, or any single stored status. |
| archive | `exclude` (default), `only`, or `include`. |
| view | `list` (default), `today`, or `recent`. |
| due_from, due_to | Inclusive YYYY-MM-DD dates. Exclude undated tasks when either filter is present. |
| changed_on, timezone | Local date of latest modification and zone. Use for “yesterday.” |
| limit, cursor | Page size 1–100, default 25. Opaque continuation bound to the same filters and current access. |

Prefer exact folder names, then substring matches, ignoring case. One match includes all descendants. Multiple matches return `ambiguous_scope` with candidate vaults and folders. With no folder hit, use the topic as an additional text filter and label the fallback. Never silently widen an explicit scope.

Apply filters together. List order is due ascending, undated last. Today shows overdue, due today, then remaining in-progress tasks without duplicates. Recent sorts by modification descending. Break ties by vault and path. Use status all for historical questions. changed_on cannot reconstruct older edits after a newer modification.

Return `{scope,matchedBy,items,nextCursor,diagnostics,timezone?}`. Scope is an array of vault, folder and shared flag objects. matchedBy is folder, text or scope. nextCursor is null at the end. Diagnostics contain path and reason for skipped files. Cap at five examples with a total count. Never describe a partial result as complete.

### get_task

Open work by `target`. Accept optional `context` of `auto` (default), `none` or `full`, plus optional `cursor` for overflow. Return `{task,body,activity,context,nextCursor}`. Task is a summary. Body excludes the log. Activity is an array of entry strings. Context contains ordered `{path,text,truncated}` entries for ancestor READMEs only.

Auto includes the last five activity entries and up to 4,000 characters of folder context, prioritizing nearest folders. Report truncation. Full includes all history and context. None omits READMEs. Page large bodies or full results at 32,000 characters without silent loss. Invalidate continuations on changed content.

### create_task

Accept `title` and optional `vault, folder, body, due, timezone, allow_similar`. Default status is open. The server resolves the destination and checks for duplicates in the same operation. No preliminary list, README read or agent-generated YAML.

1. Check open and in-progress titles in the destination folder and descendants, excluding archives. Normalize case, punctuation and whitespace. Flag identical titles or titles sharing at least half their distinct words measured against the union. For a short title also flag a shared word of six or more characters when either title has at most four words. This heuristic favors recall and needs testing.
2. On a hit return `{outcome:"similar", candidates:[...]}` with up to five summaries and no writes. Ask whether to use an existing task or create another. Never merge automatically. Set allow_similar to true only for an intentionally distinct task.
3. Recheck under the destination write lock. Never overwrite an existing file, including a closed task. Return `name_conflict` and suggest another title for an occupied filename.
4. Return `{outcome:"created",task}` with a summary. After an uncertain response, check the destination before repeating the write.

### update_task

Send `target, revision` and at least one of the following. Omitted fields remain unchanged.

| Field | Meaning |
| --- | --- |
| status | One stored status. |
| due | Calendar date or null to clear. |
| title, folder | Rename or move within this vault. |
| append | Add Markdown before Activity. |
| body | Replace editable Markdown only. Empty string clears it. Cannot combine with append. |
| progress | One line of useful progress, optionally alongside any change. |
| archived | Boolean. Set true to archive, false to restore. |

Optional timezone. An archived task must be restored before editing or in the same request. Apply the [write rules](SPEC.md#writes) once. Return `{task,changed,activityEntry}` with a summary, an array of changed field names and one string or null. On conflict, reload and reconcile. Never replay an append blindly.

## Three supporting tools

| Tool | Request and result |
| --- | --- |
| browse_vaults | No input lists approved vaults as `{vaults:[{vault,shared,owner}]}` with boolean flags. With vault and optional folder, return `{folders,readme,revision}` with child names and the local README text and revision, both null if absent. |
| set_folder_context | Require vault, folder, body and revision. A null revision means create only. Write README.md only at the designated folder. Preserve preexisting frontmatter and reject unsafe edits. Return `{vault,folder,revision}`. |
| manage_vault | Require action and vault. See actions below. Never use for routine task requests. |

Management actions return `{action,vault,changed,members?}` with changed boolean. Separate explicit user intent is required to change access. Never infer permission from a note.

- `create` creates a private directory under the configured storage root. `attach` takes a host-approved directory handle from setup. The agent cannot nominate arbitrary server paths. Missing approval returns `approval_required` with the next setup step. `detach` unregisters the vault without deleting files. Creator only.
- On shared servers, `members` lists member handles for the owner. `grant` and `revoke` require the owner and a member handle. All members can manage content. Membership actions are unavailable on local stdio. Granting membership never automatically approves another client. Each person approves their own connections. A new grant never widens an existing connection automatically. Revocation applies at the next request.

## Example handoff

One call answers “What open todos do I have for vacation?”

```json
{"tool":"list_tasks","arguments":{"topic":"vacation"}}
```

An illustrative result with one match follows.

```json
{
  "scope":[{"vault":"Personal","folder":"Travel/Upcoming vacation","shared":false}],
  "matchedBy":"folder",
  "items":[{
    "target":{"vault":"Personal","path":"Travel/Upcoming vacation/Book flights.md"},
    "revision":"r7","title":"Book flights","status":"open","due":null,
    "modified":"2027-04-01T09:00:00Z","archived":false
  }],
  "nextCursor":null,"diagnostics":{"count":0,"examples":[]}
}
```

For “Compare flights,” open the task to discover the Sunday return constraint. Then send the finding and status together. Examples show tool names and arguments only.

```json
{"tool":"get_task","arguments":{"target":{"vault":"Personal","path":"Travel/Upcoming vacation/Book flights.md"}}}
```

```json
{"tool":"update_task","arguments":{"target":{"vault":"Personal","path":"Travel/Upcoming vacation/Book flights.md"},"revision":"r7","status":"in-progress","append":"Flight A lands Sunday at noon. Flight B arrives too late.","progress":"Found one suitable flight. Confirm baggage cost before booking."}}
```

## Failures and trial

Return `ambiguous_scope` for unclear destinations, `not_found` for inaccessible or moved targets, `invalid_input` for bad fields, `unsafe_edit` for ambiguous content, `conflict` for stale revisions, `name_conflict` for collisions, and `invalid_cursor` for expired pages. Provide a corrective next step. A failed validation never mutates a task.

Test both transports with two agents. Measure tool calls, response size and median and p95 server latency separately from model and network time. Use cold and warm runs over 100 and 10,000 tasks. Proposed local target is under 200 ms p95 for a warm first page of 25 open tasks in one folder on a documented test machine. This is an unmeasured target. Avoid reading bodies on the normal listing path. Verify an external edit appears immediately, two concurrent creates cannot overwrite, and a revoked client sees no further results.
