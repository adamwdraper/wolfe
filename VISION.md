# Wolfe · Own your tasks. Work with any agent. Keep the context.

## Vision

Your work belongs to you, whichever AI agents you use.

## Mission

Give people and teams ownership of their tasks and the context around them so they can pick up work with any agent without briefing it from scratch.

## The problem

I use Claude to write code and ChatGPT to research questions about the same project. My todo list tells me what I meant to do. The conversations tell me what I tried, what I decided, and where I got stuck. Every time I switch agents, I have to put those pieces back together.

On a team, the missing context might be in someone else’s private chat. I want to share enough for a teammate and their agent to continue the work without handing over the whole conversation.

## V1 · Portable tasks for people who work with agents

A task can start as a one-line todo. As work progresses, the same file holds whatever someone needs to pick it up again.

We describe V1 as **portable task management for people who use AI agents**. It makes no promise of general agent memory. When I ask an agent to resume a task, I expect it to know what we tried and what’s left. I don’t expect it to remember unrelated conversations or build a profile of me.

- A **vault** is a collection of Markdown documents that people can keep private or share.
- A **document** is a Markdown file. It can hold a plan, research, meeting notes, or anything else worth keeping.
- A **task** is a document marked as a task with a status. Its contents are free-form Markdown.

A quick errand may need only a title and a status. A longer investigation can accumulate findings, decisions, and open questions. A reference that matters across tasks can live in its own document.

## What the first experience should feel like

1. **In Claude Code**, I say, “Add a todo to fix recurring meetings shifting by an hour.” When we investigate, Claude records what we reproduced and the question we still need to answer in the task.
2. **In ChatGPT**, I ask, “What’s still open on the calendar bug? Research that for me.” ChatGPT finds the task, reads what Claude tried, and adds its findings and suggested test cases to the same file.
3. **Back in Claude Code**, I say, “Let’s finish the calendar fix.” Claude uses the research, records what changed and which tests passed, and marks the task complete.

I chose each agent. I never named a plugin, copied a transcript, or wrote a handoff. If I leave both providers tomorrow, I can still open the file and understand what happened.

## What we want to excel at

1. **Agent-led setup and management.** Tell an agent where to keep your tasks. It installs, configures, verifies and maintains the service, then helps you manage tasks in the same conversation. No templates, migration, or project setup.
2. **An excellent agent experience.** People ask for what they need in ordinary language. The agent finds the right task and knows how to update it without being told which tool to use.
3. **Continuity across agents.** Agents keep findings, decisions, and next steps with the task as work happens. People choose who picks it up next.
4. **Minimal infrastructure.** Local use needs only our server, an MCP client, and a folder. People can also run the shared service themselves and choose which vaults each person and agent can access.
5. **Portability.** People can read, edit, and move their Markdown files without an export, subscription, or special editor. We welcome useful conventions from other tools when they keep that experience simple.

The product works independently of Obsidian, TaskNotes, and mdbase. Compatibility with any of them is a bonus. The agent is the primary interface, with optional visual interactions through MCP Apps.

## How we’ll judge V1

Can I ask a different agent what’s open, pick a task, and continue from the last useful step without repeating myself? Can a teammate do the same with a vault I’ve shared? Can we still understand our work in a plain text editor?

V1 succeeds if it does those things well, even if we never build a broader knowledge engine.

## A possible future · Learning across tasks

Over time, useful knowledge may become scattered across completed tasks. If agents repeatedly have to reconstruct the same answer from old work, that’s a reason to explore helping them maintain a current reference.

For example, after several calendar fixes, an agent might consolidate the rules for recurring meetings into one document and flag conflicting decisions for review. We should use real examples like that to decide whether automatic knowledge extraction, ongoing maintenance, new document types, or a knowledge graph would help. None is required for V1.
