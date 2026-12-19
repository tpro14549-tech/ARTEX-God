# Side-Question Long Conversations & Context Budget

Fixed on 2026-09-11. The original implementation treated JSON character length directly as token count and inherited the main task's 32K output reserve, causing valid side questions with large HTML, JS, or tool outputs to be rejected prematurely.

## Open-Source Implementation Review

- [Grok CLI side context](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/agent.ts#L739): extracts snippets from recent user/assistant text (~2,000 char budget, 400 chars max per item). Does not maintain continuous side Q&A history on this path.
- [Grok CLI independent request](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts): independent cancel signal; caps output at 2,048 tokens when supported; no tools provided.
- [Grok CLI main compaction](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/compaction.ts): estimates tokens, preserves recent items, folds new items into the rolling summary, and handles cross-turn truncation.
- [OpenCode compaction](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/compaction.ts): full-request estimation, output/safety reserve, recent content plus rolling summary, tool-free summary request (defaults: 8,000 recent budget, 4,096 summary output cap).
- [OpenCode overflow recovery](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/runner/llm.ts): attempts overflow recovery only before assistant output starts, and never recurses into the same recovery path.

ARTEX adopts separate output budgets, recent-context preservation with rolling summaries, and single-shot recovery while keeping norma v0.3.6 structured messages and tool pairing — without writing OpenCode-style compaction events into the main transcript.

## Request Budget & Execution

- Messages use norma's UTF-8 byte-based content-block estimation with a 4/3 margin, plus system prompt, tool schemas, and message framing overhead (an estimate, not exact tokenizer count).
- Side output defaults to max 8,192 tokens and never exceeds the main profile's output cap. Set `ARTEX_BTW_MAX_OUTPUT_TOKENS` (256–32,768) to override without modifying product defaults or main task params.
- Input budget = context window − output cap − safety margin (unknown windows default to 200K). Safety margin is 5% of the window (clamped to 128–8,192 tokens).
- Successful Q&A pairs load in ascending ordinal batches of up to 20. Up to 20 recent pairs are replayed verbatim, capped at 1/4 of input budget and 16K tokens.
- Older pairs fold into a rolling summary carrying provenance and context timestamps; prior assistant answers are not treated as fresh tool evidence, and the latest main snapshot takes precedence on conflicts.
- If main context still exceeds budget, only older messages in the side copy are summarized, keeping up to 8K recent tokens without splitting tool calls from their results. Oversized single pairs are summarized whole.
- Summary inputs are split in UTF-8-safe chunks matching the remaining window with a 2,048-token output cap. Empty, truncated, tool-calling, or over-budget summaries are never cached. At most 12 summary calls run per side request within the 120s timeout; hitting the cap fails explicitly.
- On a first context-overflow error before emitting text or tool calls, the request shrinks further and retries at most once (stopping immediately if estimated size does not decrease). Other errors and partial streams do not trigger recovery.
- All reported usage (summaries, failed attempts, cancellations) accumulates on the same side request. If the provider omits usage, zero is recorded rather than substituting estimates.

## Persistence & UI

`side_question_sessions.memory` stores the older-Q&A summary, covered ordinal, and main-context summary keyed by snapshot identity. `side_question_requests.context_info` records preparation stage, replayed pair count, summary flags, and budget estimates.

Summaries persist only while the original request is still running and the clear version matches; clearing also wipes caches so late writers cannot resurrect cleared data. New snapshots do not reuse old snapshot summaries. Summary fields are included in v3 task archives (defaulting to empty objects when restoring older v3 archives; v1/v2 remain compatible).

POST accepts and returns the request immediately; preparation and compaction run in the background without holding admission locks or DB transactions. SSE/history expose preparing, summarizing history, compressing snapshot, and answering stages; compaction failure saves as a terminal failed state. The UI preserves the error and restores the failed question draft without blocking the input with toast overlays; history polling no longer clears submission errors.

## Validation Record

- 19/20/21/50-pair replay, retention of older conclusions past 20 pairs, summary cache reuse across restarts: passed.
- Very long Chinese replies and code contexts, chunked budgets, tool pairing, immutable snapshots, cache invalidation on new snapshots: passed.
- Summary failure/cancel/truncation/overflow/tool-return handling, clear races, call caps, single-shot overflow recovery, no retry on partial stream: passed.
- Isolated PostgreSQL paging, restarts, v1/v2/v3 archives, archive restore of summary cache & budget metadata, legacy v3 missing fields, 20 parent sessions sharing 4 slots: passed.
- Go candidate build, frontend TypeScript check, Biome check on modified components, and isolated Next.js production build: passed.
- Built-in browser fixture verified at 1280×720 and 390×844 (compaction stage, summary hint, draft restore, no floating error toast, no horizontal overflow, zero console errors). Temporary fixture removed.
- Read-only replay against existing local Worker snapshots passed the new budget check (e.g., Worker #3's 293,085-char snapshot is no longer falsely rejected). No external model calls made.
- Live Grok test sending a private Worker snapshot was rejected by auto-approval review and was not run.
- On 2026-09-11 00:37, the local backend was restarted on user request with the original DB, data dir, and login config; binary SHA-256 matched the candidate build and `/api/health` returned healthy.

Validation commands (use an isolated test DB only):

```sh
go test -race ./sidequestion ./db ./server -run 'TestSide|TestCheckpoint|TestSnapshot|TestBuildRequest|TestService|TestMainSide|TestTaskArchive' -count=1
go build ./cmd/artex
npx tsc --noEmit
npm run build -- --webpack
```

Production frontend build ran in an isolated copy to avoid overwriting the active preview `.next`. Candidate binary `/private/tmp/artex-btw-budget-candidate` was copied to `/private/tmp/artex-btw-preview/artex` and started (backup kept as `artex.before-context-budget`).
