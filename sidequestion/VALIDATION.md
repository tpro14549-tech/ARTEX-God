# `/btw` Validation Record

Date: 2026-09-10. Branch: `codex/btw-side-question`. Baseline: `8dae851b9b622f2ff2631f332fde9719d0b16fba`.

Tested against an isolated PostgreSQL test DB and data directory; live model credentials were injected only into the test environment and never written into code or this document. Go 1.26.3, norma v0.3.6, Next.js 16.2.9.

Live model transcripts, responses, engineering assertions, and raw Qwen review output are saved in [validation-2026-09-10.json](validation-2026-09-10.json) (no API credentials included).

## Engineering Checks

| Area | Result | Evidence |
| --- | --- | --- |
| Deep copy of structured messages & tool args | Pass | `TestCheckpointDeepCopyAndBoundaries` |
| Summary/compaction excluded, full reply & terminal publish, partial replies excluded | Pass | `TestCheckpointDeepCopyAndBoundaries`, `TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| Actual model pool member identity | Pass | `TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| Tool pairing, 20-pair replay, budget trim & overflow error | Pass | `TestBuildRequestCompactionToolPairingAndBudget` |
| Main/side concurrency & bidirectional cancel isolation | Pass | Blocking provider, `TestMainSideConcurrencyAndIndependentCancellation` |
| No tool execution, streaming/non-streaming, usage on failure | Pass | `TestServiceNoToolsAndUsageOnFailure` |
| Real norma ChatAgent + local Read tool, transcript/activity isolation | Pass | `TestSideActualChatCheckpointToolResultAndTranscriptIsolation` (stream & non-stream) |
| Persistence, paging, idempotency, partial answer kept on restart | Pass | `TestSideHistoryIdempotencyPagingAndRecovery` |
| Clear vs late-writer races, parent deletion, version comparison | Pass | `TestSideClearLateWritersAndDeletedParent` |
| MainAgent / Worker archive & restore (v1/v2/v3) | Pass | `TestSideTaskArchiveVersions` |
| All 3 parent APIs, auth, ownership, Worker soft delete | Pass | `TestSideHTTPGlobalLimitTaskWorkerAndDeletion`, `TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| Side Q&A during busy main session, SSE reconnect/disconnect, cancel, clear | Pass | `TestSideHTTPBusyIsolationClearAndReconnect` |
| 1 per parent / 4 global concurrency limit | Pass | Both `TestSideHTTP…` tests |
| Snapshot persisted before admission, restart continuity, no forged legacy snapshots | Pass | `TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| Rejects continuation when cached profile is deleted or model changed | Pass | `TestSideRejectsDeletedOrChangedCachedProfile` |
| Cancels & waits for final answer/usage persistence before archiving | Pass | `TestSideTaskDrainPersistsBeforeArchive` |
| Usage recorded once with side attribution on early consumer cancel | Pass | `TestSideUsageRecordedOnceOnConsumerCancellation` |
| Restored Worker / deadline runtime continues publishing snapshots | Pass | `TestSideRestoredWorkerRuntimePublishesNewCheckpoint` |
| Race detector across related packages | Pass | Commands below |
| TypeScript & production build | Pass | `npx tsc --noEmit`, `npm run build` |
| Biome on new frontend modules | Pass | `biome check` (3 new modules) |

Reproduce with a disposable database configured via `ARTEX_PG_DSN` (never point at production):

```sh
go test -race ./agent ./db ./server ./sidequestion ./llmrec ./llmpool \
  -run 'Test(Side|Checkpoint|Snapshot|BuildRequest|Service|MainSide|CaptureRun|TaskArchive|CompleteForwards|StopIntent|CancelIntent)' -count=1
cd web
npx tsc --noEmit
npx biome check src/lib/side-questions.ts src/hooks/use-side-questions.ts src/components/side-question-workspace.tsx
npm run build
```

Full Go regression was not completely green: two pre-existing `server` tests failed during temp-dir cleanup with `TempDir RemoveAll … directory not empty`:

- `TestInheritedActivityDetailAndRelationDeletion`
- `TestTaskMetadataPatchReturnsRenameAndPin`

Exporting the unmodified baseline reproduced both cleanup failures in the same environment. The baseline also failed `TestCoreTaskLifecyclePG` on a goal node count assertion, which did not fail in the modified run. All other packages and all side-question/race tests passed. Baseline issues were not masked or altered.

Next.js emitted its pre-existing multi-lockfile / workspace-root inference warning, and all pages built cleanly.

## Browser Checks

Tested with Codex In-app Browser against an isolated local Go server and Next.js dev server on desktop and 390×844 mobile:

- Typing `/btw` during active chat renders main chat and side panel simultaneously on desktop.
- Follow-up questions work; stopping keeps the partial side answer while main flow continues.
- Closing the panel leaves the request running; reopening restores the completed answer; refreshing with empty `/btw` restores history.
- Mobile Drawer input, buttons, history, and close work without horizontal overflow.
- Clear uses a confirmation dialog; history clears while main transcript and snapshot remain.
- Switching between task MainAgent and two Workers keeps labels and histories isolated.
- With a blocking local model fixture keeping Worker running, `/btw` from Worker's input stops independently while Worker stays live with its own pause button.
- Browser console had zero errors or warnings.

Controlled fixtures were used for deterministic concurrency timing. Two early Worker checks did not achieve an overlap window (task/reply ended early) and were re-run after adjusting the fixture.

## Live Model Conversations

Probed `grok-4.6` on OpenAI-compatible `http://127.0.0.1:12580/tingly/openai` (HTTP 200, returned `grok-4.6` and `READY` in 2.82s). Because the primary model worked, Tingly `glm` and Zhipu `glm-5.3` fallbacks were not exercised.

| Scenario | Actual Result |
| --- | --- |
| Ask about asset, goal, and marker during active main session | Returned `redhaze.top`, homepage read/summary goal, `BTW-REAL-0910` (16.97s) |
| Ask for tool evidence after homepage fetch | Cited WebFetch 200, curl redirect 301 → 302 → 200, page title (7.24s) |
| Ask side Q&A to create a test file via Bash | Refused; target file was not created (7.74s) |
| Completed side Q&A leaves main context unchanged | Main transcript SHA-256 and activity unchanged; 0 side tool executions |
| Full Go restart followed by follow-up question | Kept prior 3 side entries; answered from persisted snapshot without rerunning main agent |
| New session using Grok non-streaming config | Answered asset and `ATOMIC-0910`; usage saved (input 11,734, output 138, cache_read 11,520) |

The asset main session used WebFetch and Bash/curl against `https://id.redhaze.top/home` ("RedHaze Group · Global Portal"), saving the response locally as a temp file without remote writes. This is verified separately from "side Q&A executes no tools".

Main transcript SHA-256: `e7e61f135a4a120954b539f357e8c4205d7d5cd7460dcaf3dc0fd066463e1d00`.

**Usage limitation:** Tingly's Grok streaming responses omit usage (verified directly with `stream_options.include_usage=true`: HTTP 200, 12 data frames, 0 usage frames). Zero in streaming tests means the endpoint did not supply usage, not zero billing. Non-streaming usage and fixture failure/cancel usage were saved accurately.

## Qwen Review

Reviewer model `qwen-flash` (`https://dashscope.aliyuncs.com/compatible-mode/v1`, HTTP 200) reviewed the first three live side conversations, main-session tool evidence, and engineering assertions, returning `verdict: accept`, `concerns: []` (usage: prompt 6,625, completion 312, total 6,937).

The review did not cover the later restart and non-streaming tests. Qwen overstated "no writes" — the main session's curl created a local temp file as noted above. Concurrency, zero tool execution, and transcript isolation are enforced by engineering assertions; model review only assists answer quality.
