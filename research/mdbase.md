# Should V1 use mdbase?

28 December 2026 · [PRD](../PRD.md) · [TaskNotes comparison](tasknotes.md)

**Recommendation** · Test the existing product as a baseline. Keep our Markdown format independent of Connect. If we build, make it materially easier to resume tasks across agents in an existing folder.

## Three choices we can make independently

| Choice | What we gain | What we take on |
| --- | --- | --- |
| Follow the [collection specification](https://mdbase.dev/spec/) | Portable field definitions, queries, validation and links. Individual notes remain ordinary Markdown. | Full collection recognition requires a root `mdbase.yaml`. Adding that automatically would break our promise to leave an existing vault untouched on connection. |
| Embed the [TypeScript library](https://github.com/callumalpass/mdbase) | Querying, link handling, validation, renames and a rebuildable SQLite cache. | The project describes its v0.3 API as pre-1.0 with breaking changes. Verify whether an unconfigured folder can be opened without writes before adopting it. |
| Run [Connect](https://github.com/mdbase-dev/mdbase-connect) and its [MCP gateway](https://github.com/mdbase-dev/mdbase-connect/blob/main/docs/mcp-gateway.md) | Authorization, multi-device access, sharing, revision checks and optional in-chat views. | A service deployment, account management and operational data stores. The task files remain portable. |

TaskNotes defines what a task looks like. mdbase defines how a collection of records behaves. We can read a TaskNotes-style file without requiring the user to adopt a collection schema, account or sync service.

## Fit against our PRD

**What already works on paper**

- The [MCP tool reference](https://mdbase.dev/apps/mcp/tools/) covers structured queries, compact results, pagination, revisions, changes, and record operations. A client can query open tasks and update a status. The [gateway](https://github.com/mdbase-dev/mdbase-connect/blob/main/docs/mcp-gateway.md) also provides interactive views and tool guidance for clients without a plugin.
- [Sharing](https://mdbase.dev/apps/editor/sharing/) matches our person-to-person model closely. Editors can connect apps. Viewers can authorize read-only apps. Removing a member revokes connected apps and devices, while previously copied files remain with the member.
- [MCP authorization](https://mdbase.dev/apps/mcp/) lets each client request operations on specific collections. The hosted option works with Obsidian closed. A Private collection requires an online device. Cloud copy can serve requests while personal devices are offline.

**Where the user experience differs**

- [Connect's headless daemon and CLI](https://github.com/mdbase-dev/mdbase-connect) support local access. I found no documented first-party stdio MCP command that takes an arbitrary directory and serves it directly without an account. A headless install alone does not establish that workflow.
- The [TaskNotes App setup](https://tasknotes.dev/guides/tasknotes-app/) generates type files and enables Connect sync. It advises against running two sync services on the same vault. That matters for existing Obsidian Sync or iCloud users. This applies specifically to that setup. [Connect support](https://mdbase.dev/support/) separately describes access with sync off.
- [Record updates](https://mdbase.dev/apps/mcp/tools/) can replace the body and accept an optional revision. Our server should require a revision for edits and preserve the activity log automatically. A change feed can show that a file changed. It cannot explain why a decision was made.
- A generic record interface leaves the agent to discover the right folder README, interpret open statuses and capture a useful next step. The documented tools do not guarantee those behaviors. A short set of agent instructions might suffice. Test before building.
- The documented delete tool permanently deletes a record. Our PRD asks for recoverable trash.

## What self-hosting means

The [gateway deployment guide](https://github.com/mdbase-dev/mdbase-connect/blob/main/docs/mcp-gateway.md) documents a working design for running your own endpoint. Local development starts Connect and the MCP gateway separately, with a connector serving the files. Production requires matching Connect and gateway releases, a dedicated PostgreSQL database for the gateway, persistent secrets, HTTPS, migrations and health checks. A folder-serving machine can stay online instead of deploying the optional cloud replica.

The gateway processes request and result contents in memory. It stores credentials and authorization metadata, while record payloads stay out of its database. Someone choosing a Private collection should understand that the remote gateway can still see what their agent reads.

## Adoption and hosted cost

At review time [mdbase-spec](https://github.com/mdbase-dev/mdbase-spec) showed 115 stars and 4 forks. [Connect](https://github.com/mdbase-dev/mdbase-connect) showed 37 stars and 2 forks. These are separate from TaskNotes adoption. No verified active MCP user count was found.

[Hosted pricing](https://mdbase.dev/pricing/) lists one synced collection shared with one other person for free. Plus offers ten synced collections and five other people per collection at US$10 monthly or US$96 annually.

## A trial that could change the decision

Use a disposable copy of the PRD vacation example. Put “Home by Sunday afternoon” only in the parent README. Keep an unrelated note with `status: draft`. Connect two different agents and invite a second person.

1. Measure setup time, files added, required services and permissions. Check the five-minute target separately from handoff quality.
2. Tell the first agent to compare flights. Record an actual decision and a remaining question. Start a fresh conversation in the second agent and ask “Where did we leave the vacation flights?” Check for the constraint, rationale, next action and source path without naming tools.
3. Repeat with concise instructions to consult parent READMEs and append activity. If this closes the gap, consider shipping conventions and examples before another server.
4. Have both agents edit the same revision. Check that neither edit disappears. Revoke one member’s access and verify their client loses access while the other still works.

If task behavior is good and deployment is the only obstacle, focus on a small local and self-hosted MCP option. If both work well for our users, use the existing stack. Reconsider embedding an engine only when there is a demonstrated query, indexing or compatibility problem.

**Evidence limit** · This review covers official documentation, repository documentation and published interfaces. No account was created, no vault was connected and no deployment or client workflow was tested.
