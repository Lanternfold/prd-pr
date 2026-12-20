# Current orchestrator flow

**Historical snapshot.** For the canonical implemented flow use [`FLOW.md`](FLOW.md) and [`GRAPH_AND_LOOPS.md`](GRAPH_AND_LOOPS.md).

The notes below were true at an earlier audit and are **corrected** where the engine has since grown.

**Actors:** `[ENGINE]` `[GRAPH]` `[LLM]` `[CURSOR]` `[SHELL]` `[HUMAN]` `[GITHUB]` `[CI]`

**Corrections vs the original snapshot**

- Headless **does** walk remaining READY phases in-process: `Engine.RunGraph` / `prdpr phase`. The plugin still must not call `prdpr phase`; it repeats `prepare` after each verified phase.
- `[GRAPH]` selection refuses non-READY `--phase` (`selectRunnablePhase`). READY bypass is **not** implemented.
- Default LLM adapter is still `llm.None`. Completeness/review skip the network unless an adapter is injected.
- Runtime repair still prepares a packet; `prdpr runtime` is not a fully autonomous inner restart loop.
- After verified success the engine commits by default and attempts push/PR per [GIT_GITHUB.md](GIT_GITHUB.md).

Lifecycle paths, kept distinct: **new-product bootstrap**, **existing-product continuation**, **protected orchestrator repository** (ordinary execution refused), and **authorized self-development** (explicit `SELF_DEVELOPMENT` only).

```mermaid
flowchart TB
  A["validate-prd / contractGate"] --> R["resolve target identity"]
  R -->|none| B["bootstrap Studio + Git"]
  R -->|existing intended| C0["inspect and continue"]
  R -->|orchestrator ordinary| Z["refuse"]
  R -->|SELF_DEVELOPMENT| S["dedicated self-development path"]
  R -->|ambiguous/mismatch| HUM["ask human"]
  B --> C["graph Ready"]
  C0 --> C
  S --> C
  C --> PF["preflight review (BLOCKING / DECISION_REQUIRED pause; DEFERRED continue)"]
  PF -->|pause| HUM
  PF --> D["prepare packet + Execution Contract"]
  D --> E{"interactive?"}
  E -->|plugin| F["implement in current Cursor session"]
  E -->|prdpr phase| G["cursor-agent inner RunPhase"]
  F --> H["prdpr verify"]
  G --> H
  H -->|fail| I["review / repair ≤3 / human"]
  I --> H
  H -->|verified| J["commit / push / PR"]
  J --> RV{"agent PR review"}
  RV -->|CHANGES_REQUIRED| I
  RV -->|HUMAN_REVIEW| HUM
  RV -->|APPROVED| K{"AllCompleted?"}
  K -->|no headless| C
  K -->|no plugin| D
  K -->|yes| L["runtime"]
```
