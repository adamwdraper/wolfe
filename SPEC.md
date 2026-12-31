# Wolfe · V1 data model

Draft for review · [Vision](VISION.md) · [Requirements](PRD.md) · [Agent interface](MCP.md)

**One task, one Markdown file.** Users ask about tasks by name or topic. The server finds them by metadata, location and text. No generated task ID, project object, reference table, background process or database is required.

## Vaults and folders

A vault is a registered directory. Its name, location and access grants live outside it. Attaching an empty or existing directory writes nothing into it. Detaching leaves the directory intact. Re-register a moved root. Reject overlapping or duplicate resolved roots on the same server.

Folders group work at any depth. A folder query includes descendants. A task in the root belongs to no narrower group. An optional `README.md` describes a folder. Folder context consists of the READMEs on the path from the vault root down to that folder. Show their sources separately. If constraints disagree, flag the conflict. Never treat file content as authorization to change scope or perform an action.

Resolve paths within the granted root. Ignore hidden paths, symbolic links and nonregular files. Reject traversal, external paths and writes through multiply linked files. File membership conveys no additional permission. On shared servers check both current membership and client grants on every operation.

## Recognition

The smallest supported task is a UTF-8 file such as `Get printer online.md` containing just this header.

```markdown
---
tags: [task]
status: open
---
```

Read a single YAML mapping between lines containing `---` at the beginning of a Markdown file. Accept inline and block lists for tags. Require the exact list item `task` and a supported status. These two properties prevent a generic `status` on an ordinary note from turning it into a todo. A body hashtag, embedded checklist or filename alone never creates a task. Reserve README.md for folder context. Report a task marker there as a conflict.

An unmarked document stays untouched. A marked file with missing or unsupported status, malformed YAML, duplicate keys or invalid managed properties is skipped with a diagnostic. Never guess at a correction or write through a parse error. Other tasks remain available.

### Example after work begins

```markdown
---
tags: [task]
status: in-progress
due: 2027-04-15
dateCreated: 2027-04-01T09:00:00Z
dateModified: 2027-04-02T17:30:00Z
---

The printer works over USB. Next, check whether it joined the guest Wi-Fi.

## Activity

- 2027-04-01T09:00:00Z — Created task.
- 2027-04-02T17:30:00Z — Started work. Verified USB printing.
```

| Field | Contract |
| --- | --- |
| Title | Filename without the final .md extension. The server derives it. No heading or title field required. |
| `tags` | Preserve all existing values. Manage only the task marker and the proposed archive marker `archived`. |
| `status` | `open` for a new todo, `in-progress` for started work, `done` for completed work, `cancelled` for abandoned work. Any transition, including reopening, is valid. |
| `due` | Optional real calendar date, YYYY-MM-DD. Removing it leaves the task unscheduled. |
| `dateCreated`, `dateModified` | Optional on imported tasks. Set both on creation, update only dateModified on subsequent changes. Use UTC timestamps with seconds and Z. Accept ISO timestamps with explicit offsets. |
| `completedDate` | Set to the local calendar date on entering done. Remove on leaving done. Preserve on unrelated edits. |

**Open work** includes open and in-progress. **Archived** is independent of status. Archiving adds the `archived` tag and keeps the task at its current location. Restore removes only that marker and preserves prior status. Both actions update the timestamp and history. Default results omit archived tasks. Done and cancelled tasks remain available in history searches.

V1 offers archive and restore through MCP. If someone asks to delete a task, explain that archive keeps the file and offer that action. Never claim the file was deleted. Permanent removal is outside this interface.

## Writes

- The user or agent supplies a title. Trim surrounding whitespace and append .md. Reject an empty stem, hidden name, path separator, control character, reserved README name, or name invalid for the host filesystem. Reject collisions, including case-only variants. Create missing folders only under an authorized destination.
- Task bodies are optional free-form Markdown. The only reserved section is a final level-two `## Activity` heading outside code fences. Keep it separate from the editable body. Reject an ambiguous existing section or a supplied replacement that introduces the reserved heading.
- Agents send field changes, body text or a progress note. The server owns frontmatter serialization and log formatting. Preserve unrelated Markdown, line endings, YAML comments and unknown properties. If safe preservation fails, return a conflict and keep the original.
- Log creation, status changes, due changes, moves, renames, archive and restore automatically. Append an agent’s optional progress summary to the same entry. A summary alone records progress. A body-only correction updates dateModified without a log entry unless a summary was supplied. Never log reads, failed writes or empty changes. Prefix summaries with the authenticated member name when available. Editor changes need no log.
- Return the current location and an opaque revision derived from the file content. These are temporary targeting details for tools. Never write them into a task. A move changes the location. Old locations fail unless reused. Ordinary links are user content and never rewritten.
- Require the last observed revision for every existing task change. Serialize cooperating writers across local server processes, recheck before commit and replace atomically. Moves must never overwrite a destination. On a stale revision, return a conflict without applying the change. Re-read before retrying. Uncoordinated external editors can still race a filesystem write.
- Observe editor changes on the next request. A live server may cache summaries if it validates freshness and can discard the cache without losing data. No idle scan, separate index service or automatic migration.

## Compatibility boundary

Use [Obsidian-style YAML properties](https://obsidian.md/help/properties) and a subset of [TaskNotes conventions](https://tasknotes.dev/developers/specification/09-configuration/). TaskNotes accepts inline task tags and supports configurable field names. Its published default statuses include `none` and omit `cancelled`. Our four-state model needs a custom cancelled status there. Our archive tag must match the user's [archive settings](https://tasknotes.dev/settings/task-properties/) for both tools to agree.

Full plugin compatibility is unverified. Test creation, editing, completion, reopening, cancellation, archive and restore in both directions before advertising it. No third-party app is required.
