
# Lecture 14. From Single Loops to Graph Engineering


## Take the Graph Apart: Nodes, Edges, State, Routing

Strip the graph down to four plain parts.

**Node**: a unit of work with a responsibility. It can be:
- deterministic code (run tests, compute coverage)
- a model call (generate docs)
- a tool (git commit, send a message)
- a full agent — with its own loop, able to understand goals, use tools, and retry on its own

What a node is allowed to be is the real dividing line between graph engineering and workflow engineering. More on that below.

**Edge**: how work hands off between nodes. It's not just "do A, then B" — an edge can express:
- **Parallelism**: after A, B and C start at the same time
- **Conditionals**: tests pass, go left; tests fail, go right
- **Failure/retry**: a node dies, it loops back into itself
- **Rollback**: verification fails, return to the implementation node three hops back

**Shared State**: the data package passed between nodes. Requirements, research notes, code versions, test results, review conclusions — all written to the same shared workspace. Nodes don't shout at each other; they all read and write the same state.

**Routing Rules**: decide where execution goes next. This is the graph's control flow, in the plainest possible terms:

> Tests pass → ship. Tests fail → back to the implementation node. Not enough information → back to the research node.

Assemble the four parts and a typical development graph looks like this:

```mermaid
flowchart TD
    S["Shared State<br/>requirements / notes / code / results"] --- R["Research node<br/>Agent: locate the problem"]
    R -->|"plan"| I["Implement node<br/>Agent: write changes + tests"]
    I -->|"code"| V["Verify node<br/>Agent: independent review + run tests"]
    V -->|"failed"| I
    V -->|"passed"| M["Merge node<br/>code: commit + update state"]
    M -->|"state update"| S
    I -->|"not enough info"| R
```
