[中文版 →](../../../zh/lectures/lecture-13-loop-engineering/)

> Code examples: [code/](https://github.com/walkinglabs/learn-harness-engineering/blob/main/docs/en/lectures/lecture-13-loop-engineering/code/)
> Practice project: [Project 07. Build Your First Automated Loop](./../../projects/project-07-loop-engineering-first-loop/index.md)

# Lecture 13. From Manual Prompting to Autonomous Loops

## The Six Primitives of a Loop

Osmani decomposed a loop into five core building blocks, plus one memory layer that threads through all of them — six things in total, but the memory layer occupies a special status: it's not a component on the same level as the others; it's the spine that everything else depends on.

The diagram below draws all six as a ring so you can see the full picture at a glance. But remember: External State isn't just another stop on the loop — it's the foundation the whole loop rests on.

```mermaid
flowchart LR
    A["Automations<br/>Scheduled triggers"] --> W["Worktrees<br/>Parallel isolation"]
    W --> S["Skills<br/>Codified project knowledge"]
    S --> C["Connectors<br/>External tool access"]
    C --> SA["Sub-agents<br/>Maker / checker split"]
    SA --> ES["External State<br/>Cross-iteration memory"]
    ES --> A
```

### 1. Automations — The Heartbeat

Without automation, a loop isn't a loop — it's a one-off run you did manually.

Both Claude Code and Codex have full scheduling systems, but they use different names and layers. Roughly mapping from lightest to heaviest:

| Layer | Claude Code | Codex | Notes |
|-------|-------------|-------|-------|
| In-session polling | `/loop` | Thread automation | Tied to current session, dies when session closes |
| Local scheduled tasks | Desktop scheduled tasks | Standalone automation (local mode) | Runs while machine is on, can access local files |
| Cloud scheduled tasks | Cloud Routines | — (no native cloud scheduler) | Runs while machine is off |
| Event triggers | Routines (API / GitHub Webhook) | Standalone automation + plugins | Triggered by external events |
| Fully self-hosted | GitHub Actions / self-hosted cron | `codex exec` + cron | Full control |

**Codex's Automations tab** is the scheduling entry point. Pick the project, the prompt, the cadence, and whether it runs on your local checkout or a background worktree. Runs that find something land in a Triage inbox; runs that find nothing auto-archive. OpenAI uses them internally for daily issue triage, CI failure summaries, commit briefings, and hunting for bugs introduced last week.

Codex automations come in two flavors:
- **Thread automation** — Heartbeat-style recurring wake-up calls attached to a thread, preserving context. Good for continuous follow-up on a single thing, like monitoring a long-running command or polling PR status. The equivalent in Claude Code is `/loop`.
- **Standalone automation** — Each run starts fresh, results go to Triage. Good for daily/weekly independent tasks like briefings or dependency scans. The equivalent in Claude Code is Desktop scheduled tasks.

Claude Code's system is layered more granularly:

- **`/loop`** — Lightweight in-session scheduled repetition. Works while your terminal is open, dies when the session closes, auto-expires after 7 days. Good for temporary monitoring during your current work session.
- **Desktop scheduled tasks** — Runs while your machine is on, survives session restarts, minute-level intervals. Good for recurring work that needs local file access.
- **Cloud Routines** — Runs on Anthropic's cloud infrastructure, survives your machine being off, 1-hour minimum interval. Supports three trigger types: scheduled, API call, GitHub webhook. Good for daily tasks that don't need your local environment.
- **GitHub Actions / self-hosted cron** — Fully under your control, runs however you want. Good for scenarios with special environment or security requirements.

```bash
# Claude Code: run tests every 30 min, fix failures (within current session)
/loop 30m Run the test suite and fix any failing tests

# Claude Code: check deploy status every 15 minutes
/loop 15m Check if the production deploy succeeded and report status
```

Automations are the heartbeat. Without them, the loop is a blueprint that never wakes up.

### 2. Worktrees — Isolation at Scale

As soon as you run more than one agent, file collisions become the inevitable failure mode. Two agents writing to the same file is exactly the headache of two engineers committing to the same lines without consulting each other.

`git worktree` solves this: each agent works on its own branch in its own directory. They physically cannot touch each other's checkout.

Claude Code and Codex both ship worktree support. When you use `--worktree` or `isolation: worktree` on a sub-agent, each helper gets a clean, independent checkout that cleans up after itself. Worktrees remove the mechanical collision problem — but remember: **your review bandwidth is still the ceiling.** How many parallel agents you can supervise determines how many worktrees you can actually run.

### 3. Skills — Stop Re-Explaining Your Project

A skill is how you stop re-explaining the same project context every session. It's a folder containing a `SKILL.md` with instructions and metadata, plus optional scripts, references, and assets.

Codex and Claude Code support the same format. Skills are invoked directly with `/skill-name` (Codex also supports `$skill-name`), or triggered implicitly when the task matches the skill description.

Skills are fundamentally about paying your intent debt. An agent starts every session cold — it fills any gap in your intent with a confident guess. A skill is that intent written down on the outside: the conventions, the build steps, the "we don't do it this way because of that one incident" — written once, read every run.

### 4. Connectors — Your Loop Touches Real Tools

A loop that can only see the filesystem is a small loop. Connectors (built on the MCP protocol) let the agent read your issue tracker, query a database, hit a staging API, drop a message in Slack.

Codex and Claude Code both speak MCP, so the connector you wrote for one usually works in the other. Connectors are the difference between "here is the fix" and a loop that opens the PR, links the Linear ticket, and pings the channel once CI is green — by itself, inside your actual environment, not just in a terminal.

### 5. Sub-agents — Keep the Maker Away from the Checker

The most structurally valuable design choice in a loop is splitting the one who writes from the one who checks. The model that wrote the code is way too generous grading its own homework. A second agent, with different instructions and sometimes a different model, catches what the first agent talked itself into.

The classic three-role split:

```mermaid
flowchart LR
    Explorer["Explorer Agent<br/>Read codebase, locate issues"] --> Implementer["Implementer Agent<br/>Write fix, write tests"]
    Implementer --> Verifier["Verifier Agent<br/>Independent review, run verification"]
    Verifier -->|"Fails"| Implementer
    Verifier -->|"Passes"| Output["Output"]
```

Claude Code's `/goal` runs this under the hood — a fresh, independent session judges whether the loop should stop, not the session that did the work. This is called **generator/evaluator separation**, and it is the single most important reliability guarantee in loop design.

### 6. External State — The Loop's Memory

Models forget everything between runs. Memory must live on disk, not in the context window.

This sounds too simple to matter, but it's the same trick every long-running agent depends on. A markdown file, a Linear board — anything that lives outside a single conversation and holds what is done, what is in progress, and what is next. The agent forgets. The repository doesn't.

These six primitives are your loop design toolkit. You don't need all of them for every loop. But you need to know when to reach for which one.

## A Complete Loop, Anatomized

Wire all six together and here's what a real morning triage loop looks like:

```mermaid
flowchart TD
    Trigger["Every morning at 9:00 AM<br/>Automation fires"] --> Read["Read external state<br/>Yesterday's claude-progress.md<br/>Open GitHub issues"]
    Read --> Triage["Triage Skill kicks in<br/>Classify and prioritize findings"]
    Triage --> Fork["For each actionable item<br/>Fork an isolated Worktree"]
    Fork --> Implement["Implementer Sub-agent<br/>Write fix + tests"]
    Implement --> Verify["Verifier Sub-agent<br/>Independently run tests + lint + review"]
    Verify -->|"Fails"| Retry["Retry queue<br/>Try different approach"]
    Retry --> Implement
    Verify -->|"Passes"| PR["Connector: Open PR<br/>Link issue, update progress file"]
    PR --> Memory["Write to External State<br/>Update claude-progress.md<br/>Record this round's results"]
    Memory -->|"Work remains"| Fork
    Memory -->|"All done or blocked"| Inbox["Results land in Triage inbox<br/>Waiting for your review"]
```


### The Nine-Step Ratchet Loop

At the heart of autoresearch is a **ratchet** — it only moves forward, never backward. Each iteration strictly follows nine steps:

```mermaid
flowchart TD
    1["1. Read direction<br/>Load program.md"] --> 2["2. Survey current state<br/>Read train.py + past results"]
    2 --> 3["3. Propose hypothesis<br/>Think of a change to try"]
    3 --> 4["4. Modify code<br/>Edit train.py"]
    4 --> 5["5. Snapshot<br/>git commit"]
    5 --> 6["6. Run training<br/>Fixed 5-min wall clock"]
    6 --> 7{"7. Evaluate<br/>Did val_bpb improve?"}
    7 -->|Yes| 8a["8a. Keep<br/>Commit stays<br/>Write to results.tsv"]
    7 -->|No| 8b["8b. Revert<br/>git reset HEAD~1<br/>Log the failure"]
    8a --> 9["9. Next round<br/>Go back to step 1"]
    8b --> 9
```


## 