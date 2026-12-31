# Obsidian Tasks and our V1

Research snapshot, 29 December 2026 · [PRD](../PRD.md) · [TaskNotes comparison](tasknotes.md) · Documentation and source review only

## Recommendation

Keep one file per tracked task for V1. Borrow the ability to find actions where people wrote them. Try an optional, read-only search for checkboxes in meeting notes and daily notes before building a second way to edit tasks. Both kinds of result can appear in one agent conversation if each result says what it represents and where it came from.

The [Obsidian directory](https://community.obsidian.md/plugins/obsidian-tasks-plugin) showed 4.8M downloads, compared with [3.1M for TaskNotes](https://community.obsidian.md/plugins/tasknotes). That makes inline capture worth investigating. Download totals cannot tell us how many active users want agents to edit checkboxes.

## What Tasks does particularly well

A user can capture work in the middle of a conversation without deciding on a filename, folder or template. A query elsewhere in the vault can collect those lines. Checking off a result updates the original note. The same action can appear in a project view and a daily view with only one copy to maintain. [Getting started](https://github.com/obsidian-tasks-group/obsidian-tasks/blob/main/docs/Getting%20Started/Getting%20Started.md) · [Query filters](https://publish.obsidian.md/tasks/Queries/Filters)

For example, a user writes this in `Travel/Planning meeting.md`.

```markdown
## Passports
Sam is away until Friday. Ask before booking flights.
- [ ] Check passport expiry dates 📅 2027-04-15
```

A dashboard can find it with this query.

```tasks
not done
path includes Travel/
sort by due
```

For our handoff, the sentence above the checkbox may be the most useful part. An agent should cite the source heading and read the surrounding section before suggesting a next step. If that section contains three tasks, appending findings to the bottom of the meeting note leaves the next agent guessing which task they belong to.

## Where compatibility gets difficult

| Question | How Tasks works | Consequence for our server |
| --- | --- | --- |
| What counts as a task? | Ordinary checklist items qualify by default. An optional [global filter](https://github.com/obsidian-tasks-group/obsidian-tasks/blob/main/docs/Getting%20Started/Global%20Filter.md) can narrow the selection, for example to lines containing `#task`. | A packing list can inflate open counts. A checklist inside a tracked file can duplicate the work its parent represents. Keep matches separate from the default list. |
| What does a symbol mean? | Users configure [status symbols and transitions](https://publish.obsidian.md/tasks/Getting%20Started/Statuses/Status%20Settings). [Status types](https://publish.obsidian.md/tasks/Queries/Filters) include on hold and non-task. | Preserve unfamiliar symbols verbatim. A nonblank box alone cannot establish completion. |
| Which line should change? | [TaskLocation](https://github.com/obsidian-tasks-group/obsidian-tasks/blob/main/src/Task/TaskLocation.ts) records file and line information. Optional [dependency IDs](https://github.com/obsidian-tasks-group/obsidian-tasks/blob/main/docs/Getting%20Started/Task%20Dependencies.md) have no uniqueness check. The guide shows both emoji and Dataview field syntax. | Line numbers shift after edits. Even an ID can be ambiguous. Any future write needs a fresh file revision and a unique match. |
| What happens on completion? | A [recurring task](https://publish.obsidian.md/tasks/Getting%20Started/Statuses/Recurring%20Tasks%20and%20Custom%20Statuses) can produce another occurrence. The [implementation](https://github.com/obsidian-tasks-group/obsidian-tasks/blob/main/src/Task/Task.ts#L435-L459) clears the new occurrence’s block link, ID and dependencies. | Replacing a space with `x` can silently lose the next reminder. Leave recurring completion to Tasks. |

## Can we use the same MCP interface?

Yes for discovery. A search can return a tracked task with its path or a checkbox with its source path, heading, line excerpt and revision. Keep the existing task operations scoped to files with a valid `task_status`. A checkbox hit gives the agent a place to read further. It does not authorize treating the whole note as a task.

For writes, the plugin’s [toggle API returns changed text](https://github.com/obsidian-tasks-group/obsidian-tasks/issues/3287). The caller still has to locate the original and save the change. Depending on an Obsidian plugin at runtime would also break our offline folder requirement. Matching its behavior independently would require handling user settings, recurrence and concurrent edits.

## Smallest useful trial

Use a disposable folder with Obsidian closed and two agents connected to the same directory. Compare ordinary text search with a separate checkbox search.

1. Put the example in a meeting note. Add a packing list, a fenced code example and a tracked task with nested steps. Ask what is open for travel. Verify the default count stays unchanged and the optional search skips code examples.
2. Ask a second agent why booking is waiting. Check whether it finds Sam’s return date and cites the meeting heading without being told which file to open.
3. Duplicate the checkbox under another heading and insert a paragraph above the original. Ask to complete it. Verify the agent distinguishes both locations, explains the read-only limit and leaves the file unchanged.
4. Ask explicitly to track one result as a separate task. Create a task file with a source link and the relevant constraint. Leave the original intact and explain that the checkbox and task now have independent statuses. Repeat the handoff and check for duplicate reporting.

If plain search already recovers the decision reliably, keep V1 as drafted. If checkbox search materially improves discovery, ship that capability separately. Revisit inline writes only if users repeatedly need the original checkbox to remain authoritative after the handoff.
