# ARTEX `/btw`

Regular chat, task MainAgent, and a task's own Workers support independent side questions. Type `/btw <question>` in the main input box to submit; an empty `/btw` or the "Side Q&A" button opens history. Desktop uses a resizable side panel; mobile uses a Drawer.

Side answers are generated from a snapshot of the agent's context at submission time, supporting streaming, follow-ups, stopping, and clearing. Closing the panel, refreshing the page, or disconnecting SSE does not cancel the model request. Stopping affects only the current side answer; clearing cancels it and deletes side history while preserving the main context snapshot.

## Implementation Boundaries

Uses Go, norma v0.3.7, Next.js, and existing Markdown / ResizablePanel / Drawer / AlertDialog components; no modifications to norma source or extra dependencies were added. Planner, Workers inherited from other tasks, and tool-style subtask escalations are out of scope.

```mermaid
flowchart LR
    A[Main Agent QueryDeps] --> B[Actual Provider Binding]
    B --> C[Immutable Structured Snapshot]
    B --> D[Main Agent Normal Tool Loop]
    C --> E[(PostgreSQL Latest Snapshot)]
    E --> F[Snapshot + Recent Successful Side Q&A + Question]
    F --> G[SideQuestionService Single Provider Call]
    G --> H[(Independent Side History & Usage)]
    H --> I[Accumulated Answer SSE / Side Panel]
```

- `capture.go` marks main-loop requests only in `Options.Deps.CallModel / CallModelSync`. The provider decorator sits inside the concrete model after pool selection, so it records the actual selected model; compaction and summary requests do not overwrite snapshots.
- Snapshots publish at request start, full model reply, and run termination. Partial in-progress replies are not published; tool calls stay paired via norma's `MessagesForAPI`, and tool results enter the snapshot at the next main model request or run termination. Stream aborts keep the last valid boundary.
- Snapshots deep-copy structured messages, system prompts, tool definitions, and generation params via JSON. Model inference does not hold snapshot locks or DB transactions.
- `SideQuestionService` calls the concrete provider directly; when needed it summarizes side history first, and final answers retry once after shrinking only on a first context-overflow error before any text/tool output is emitted. No agent session is created, and it does not attach to tool executors, main transcript, activity stream, task graph, or task model failover chains. Tool definitions are preserved only for compatibility with structured tool context; summary requests provide no tools. Returned tool calls have no execution path.
- One running request per parent session, max four per server process, 120s timeout per request, using an independent cancel context under the service lifecycle.
- Side requests retain model profile references and non-sensitive identity digests, fetching credentials from current config at call time. If the profile is deleted or identity fields (model, protocol, URL) change, the main agent must run again to refresh the snapshot. Tests do not alter product default models.

## Persistence & Recovery

`db/schema.sql` automatically creates `side_question_sessions` and `side_question_requests`. The former stores parent resources, latest snapshot, run ID, version, and clear version; the latter stores question, accumulated answer, status, model, snapshot timestamp, usage, event sequence, and paging ordinal.

Parent session keys use conversation ID, or task ID + exploration ID + intent ID (Workers are not keyed by reusable execution slots).

Snapshots coalesce per parent session and flush every 250 ms; DB compares `(run_id, version)` to prevent stale overwrites. Side submission flushes the chosen snapshot first. Large in-memory snapshots are released after successful persistence; failures retain the pending version. Accumulated streaming answers persist at most every 250 ms, with terminal states saved immediately and retried finitely on DB errors.

On startup, leftover `running` requests are marked `interrupted`, preserving partial answers and usage without auto-replaying. The latest saved context can be queried directly. Legacy sessions without snapshots require running the main agent first rather than reconstructing context from UI logs.

Clearing increments the clear version and deletes requests; conditional updates prevent late callbacks from writing back. Physical parent deletion relies on foreign-key cascade; Worker soft deletion removes side data in the same transaction and rejects late snapshots. Task archiving blocks new requests, waits for the main flow to stop, cancels side requests, and waits for persistence. Archive format is v3 while staying compatible with v1/v2 archives lacking side-question tables.

Full history is preserved and paged by ordinal cursor (up to 20 items/page). Model calls replay up to the last 20 successful Q&A pairs within a token budget, maintaining a rolling summary for older pairs. When main context exceeds budget, only older portions of the side copy are summarized, keeping recent structured tool calls and results intact. Summarization, progress, and usage share the concurrency, cancellation, and 120s timeout limits. See [CONTEXT_BUDGET.md](CONTEXT_BUDGET.md).

## HTTP Contract

The following paths act as `{parent}`, inheriting existing auth and resource checks:

- `/api/conversations/{id}`
- `/api/tasks/{id}/chat`
- `/api/tasks/{id}/intents/{iid}`

| Request | Response & Behavior |
| --- | --- |
| `GET {parent}/side-questions?before={ordinal}` | `items` newest-first, separate `current` running state, `snapshot` metadata, `next_cursor` (0 = latest page / no next page) |
| `POST {parent}/side-questions` | JSON `{ "question": "…", "client_request_id": "UUID" }`; returns 202 with new request object, or 200 with existing object for matching ID & question |
| `DELETE {parent}/side-questions` | Cancels and clears side Q&A for the current parent session |
| `GET /api/side-questions/{requestID}/events` | `snapshot` SSE events with monotonic `id` and full accumulated request object in `data`; sends `cleared` on clear |
| `POST /api/side-questions/{requestID}/cancel` | Explicit cancellation; terminal state readable from history or SSE |

Questions are capped at 4,000 characters. Missing snapshot, changed model config, busy parent session, or idempotency ID conflict returns 409; global concurrency limit returns 429. Every SSE connection begins by sending the accumulated state rather than relying on prior chunks. The frontend merges by request ID + sequence number and discards stale callbacks when switching parents or clearing.

## Validation & References

Automated checks, live model runs, and known limitations are documented in [VALIDATION.md](VALIDATION.md).

Independent request design references [Grok CLI side-question.ts (pinned commit)](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts), and runtime isolation references [OpenCode (pinned commit)](https://github.com/anomalyco/opencode/tree/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b). ARTEX uses norma's structured messages directly instead of stitching text from frontend logs.
