# Status: the catalog build compiles again, the six half-written errors are fixed, this fix session is not finished

Written 2026-12-11 16:32 CET (Friday) at HEAD `f2fbc3c`. The session started at `ea53dce`; the
auto-commit daemon committed this session's fixes as heuristic commits in between (`66e8df7`
carries `internal/catalogbuild/flows.go`).

**Scope of verification.** Verified on the working tree at report time with these commands:

| Check                       | Command                                     | Result                                                                                                                                 |
| --------------------------- | ------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| Build of the full tree      | `go build ./...` in the repo                | passes. All six compile errors documented on 2026-11-26 and re-confirmed on 2026-12-11 are gone                                        |
| Vet                         | `go vet ./...`                              | no output                                                                                                                              |
| Tests                       | `go test ./...`                             | pass. Only `internal/naming` has tests; 12 packages still have none (unchanged, pre-existing)                                          |
| Compile-error inventory     | the 2026-11-26 report section 5 item 2 list | every item addressed, see section 1; the dead code its "next" list ordered deleted is deleted                                          |
| End-to-end catalog build    | not run                                     | nothing calls `catalogbuild.Build` yet (the exporter wiring does not exist), so no catalog page was ever produced by the new code      |
| gopls diagnostics           | read, then distrusted                       | stale cache kept listing deleted symbols at old line numbers after the edits; `go build` is the authority, gopls needs a restart       |
| ruff on `scripts/plan/`     | not fixed                                   | the 3 findings (RUF007 x2, RUF015) from this morning's buildflow run still stand                                                       |
| `go mod tidy`               | not run                                     | root module and the spike module are still flagged by the buildflow preflight                                                          |
| buildflow re-run            | not run                                     | the gate has not been re-proven after the Go fixes                                                                                     |
| `scripts/plan/plan_data.py` | read only via `git status`                  | a concurrent session is rewriting it (committed at 16:26 with +92/-34, plus +390/-25 still uncommitted). This session did not touch it |

Not verified, and why: `golangci-lint`, `dprint`, the EventCatalog linter and `nix build` were
never run on the new code; the builder has no caller, so every runtime claim about `addFlows` is
a reading claim, not a run claim. `buildflow --fix` was the trigger of this session and was not
re-run afterwards.

---

## 0. In one paragraph

The session answered one word: "fix", attached to a red buildflow run. The root cause was known
and documented: commit `392b30d` (2026-11-26) shipped `internal/catalogbuild` with six compile
errors on purpose, its own commit message promised "the follow-up commit fixes it", and that
follow-up never landed in fifteen days. This session read the two status reports, the catalog/v4
v4.16.1 API, the spike's golden flow page and the compiler's flow construction, then fixed all six
errors and deleted the dead code the 2026-11-26 report had already ordered deleted. The tree
builds, vets and tests green again. The session was interrupted mid-fix by this report: the ruff
leg, `go mod tidy`, a real run of the builder and the buildflow re-run are still open.

---

## 1. a) Fully done

| Item                                                                                                                                                                  | Evidence                                                                                                                                                                                                          |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Root cause of the red tree identified and stated: deliberate half-work in `392b30d`, follow-up never landed                                                           | `git show 392b30d` ("the tree does not compile yet"), both status reports list the same six errors unchanged                                                                                                      |
| `sortedKeys` (stores.go:46): replaced with the standard library, no hand-rolled helper                                                                                | `slices.Collect(maps.Keys(...))` for both maps, one final `slices.Sort`                                                                                                                                           |
| `ringColor` declared twice: the stores.go copy deleted, the used catalogbuild.go copy kept                                                                            | only one declaration remains; stores.go lost all three stray colour helpers                                                                                                                                       |
| `serviceIDs` type errors (catalogbuild.go:115, services.go:121): split into two honest helpers                                                                        | new `serviceIDsInContexts([]model.Context)` for the group domain; new `catalogServiceIDs([]string)` maps `message.Users`; `serviceIDs(context)` now delegates, and its never-used empty-context catch-all is gone |
| `addFlows` written: one EventCatalog flow per variant (the decision recorded 2026-11-26), service steps between the message steps, chained `next_step`, variant badge | new `internal/catalogbuild/flows.go`; shape mirrors the spike's golden `flows/order-to-cash/index.mdx`; consecutive steps of the same service are collapsed to one step                                           |
| Former `addDecisions` call site given a real body: registers the handed-in decision records and docs                                                                  | `addDocs` iterates `Options.ADRs` and `Options.Docs`; every field of `Options` is now consumed                                                                                                                    |
| Dead code from the 2026-11-26 next list deleted: `sorter` field, `example()` (with its `encoding/json/v2` import), `messageView` type                                 | grep confirms no references; the imports shrank accordingly                                                                                                                                                       |
| Badge text colour now comes from the palette for service-kind badges (report item 3): white text only where the swatch says white is readable                         | new `kindBadge(content, swatch)`: gateway yellow gets dark text; ring and variant badges keep the simple `badge`                                                                                                  |
| Whole tree green again                                                                                                                                                | `go build ./... && go vet ./... && go test ./...` all pass at `f2fbc3c`                                                                                                                                           |

## 2. b) Partially done

| Item                                 | What exists and works                                                                         | What is missing                                                                                                    |
| ------------------------------------ | --------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| This session's fix task              | The Go leg: six errors fixed, dead code deleted, tree green, verified                         | ruff (3 findings), `go mod tidy` (2 modules), buildflow re-run, golangci-lint on the touched files                 |
| T07 catalog build                    | Compiles; teams, stores, entities, domains, services, messages, flows, docs all have builders | Nothing ever runs it: no CLI wiring, no exporter call, no catalog tree produced, no direction fix, no smoke proof  |
| Verification of the new flow builder | Compiles and vets; the design was checked against the spike's golden flow page                | Zero tests; the first real run may still fail on details only a run can show (badge colours, ref ids, empty steps) |

## 3. c) Not started

| Item                                        | Note                                                                                                    |
| ------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| ruff fixes in `scripts/plan/render_plan.py` | RUF007 x2 (`zip(MILESTONES, MILESTONES[1:])` → `itertools.pairwise`), RUF015 (`[...][0]` → `next(...)`) |
| `go mod tidy`                               | root module and `docs/research/spikes/2026-11-25_catalog-v4-model-only`                                 |
| buildflow re-run                            | the gate that failed this morning has not been re-proven                                                |
| Smoke test of `catalogbuild.Build`          | compile the thin slice, build the catalog, count the resources                                          |
| CLI wiring of the catalog build             | a `catalog` command or lint leg so the builder runs for real from now on                                |
| golangci-lint on the touched package        | the new code has never met a linter                                                                     |
| Tests for `catalogbuild`                    | the package still has none                                                                              |

## 4. d) Totally fucked up

| # | Problem                                                                                                                                                                                                                                                                                              | Damage                                                                                             |
| - | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| 1 | **The fix is blind, not proven.** `addFlows` and `addDocs` were written against my reading of the golden spike and the v4.16 API, and nothing has ever executed them. The first real run can still fail: message ref forms, badge colour names, a flow with zero variants, a step with an empty `By` | A green `go build` is not a green catalog; the builder is unproven at runtime                      |
| 2 | **I renamed a call site on my own authority.** `addDecisions` became `addDocs` because catalog/v4 has no resource for `model.Decisions` or `model.Triggers` and the only unconsumed `Options` fields were ADRs and custom docs. That is an interpretation, not a recovered intent                    | Needs owner sign-off; if the author meant something else, the name and the body are wrong together |
| 3 | **The tree was red for fifteen days by policy, not accident.** `392b30d` committed six errors on purpose, its message promised a follow-up that never came, and two status reports then documented the same red state. Every `erp-graph lint` run was impossible at HEAD the whole time              | The compiler could not be run at HEAD from 2026-11-26 to today; today's Lean report inherited that |
| 4 | **The auto-commit daemon swept mid-edit states again** (2026-11-26 report item 4, third occurrence). My fixes landed as `chore: auto-commit ... (heuristic)` with no meaningful message; `flows.go` arrived in a one-file heuristic commit                                                           | History cannot explain why the builder exists; the report is the only real changelog               |
| 5 | **Two sessions share one HEAD.** A concurrent session is rewriting `scripts/plan/plan_data.py` (+390/-25 uncommitted at 16:32, an earlier chunk already committed at 16:26) while this session edited `internal/catalogbuild`. Both commit through the same daemon                                   | Merge and semantics risk if both continue; this session leaves `scripts/plan/` untouched           |
| 6 | **gopls lied for the whole session** (2026-11-26 report item 16, repeat). It kept the six deleted errors at stale line numbers after every edit. I distrusted it and verified with `go build` — right call, but the editor view was wrong until the end                                              | Any session that trusts the diagnostics panel here wastes time on ghost errors                     |
| 7 | **Flow service steps cast service ids through `catalog.MessageID`**, because the library's `FlowStepRef = Ref` types every ref id as a message id. The code is correct but the type is a lie the library forces                                                                                      | Upstream note for go-cqrs-lite: service/data-store refs in flow steps deserve their own ref types  |
| 8 | **Ring and variant badges still hardcode white text.** Only the service-kind badge got palette-driven text colour; the compensation variant's amber badge keeps white-on-amber, which is marginal contrast                                                                                           | Cosmetic debt, visible in the rendered catalog once the exporter runs                              |

## 5. e) What we should improve

1. **Green before new, for real.** Committing a red tree on purpose with a promised follow-up is
   how the tree stayed red for fifteen days. If a package must stop mid-way, land failing stubs
   with full signatures and a doc comment stating the intended behaviour, so the next session
   recovers intent instead of inventing it.
2. **Test with the code.** A smoke test over the thin slice (compile, build, count) would have
   proven `addFlows` today and would guard every later change to the builder. `catalogbuild` has
   zero tests and no caller; it is the least-trusted code in the repo.
3. **Wire the builder into the CLI as soon as it compiles**, even behind a flag: a builder nobody
   runs is a builder nobody verifies, and the exporter wiring has been "not written yet" for
   fifteen days.
4. **Trust `go build` over gopls in this repo**; restart gopls after multi-file edits. Two
   sessions in a row have reported ghost diagnostics.
5. **One session per working tree.** The concurrent `plan_data.py` rewrite and this session race
   on the same checkout and the same commit daemon; the fleet pattern of one checkout per agent
   exists for exactly this.
6. **Commit messages should carry meaning.** The heuristic auto-commits bury the session's real
   changes; the meaningful message belongs to the session, not the daemon.

## 6. f) Up to 50 things to do next

Ordered: 1 to 6 finish this session's own fix list, 7 to 14 make the catalog build trustworthy,
15 to 30 are the carried-over M1 and content work from the two previous reports, unchanged.

| #  | What                                                                                                                                  |
| -- | ------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | Fix the 3 ruff findings in `scripts/plan/render_plan.py` (pairwise twice, `next()` once) and verify with ruff                         |
| 2  | `go mod tidy` in the root module and the spike module                                                                                 |
| 3  | Smoke test: compile the thin slice, run `catalogbuild.Build`, assert the resource counts (teams, stores, services, messages, 3 flows) |
| 4  | golangci-lint run over the touched package, fix what it finds                                                                         |
| 5  | Re-run `buildflow --fix` and confirm the go-fix / go-mod-update failure loops are gone                                                |
| 6  | Get owner sign-off on the `addDocs` interpretation (question g1) and rename or keep                                                   |
| 7  | Wire the catalog build into `erp-graph` as a command so the builder runs for real                                                     |
| 8  | Exporter wiring: EventCatalog tree, plain reference tree, `catalog.index.json`                                                        |
| 9  | Direction fix: sent commands and queries in `sends` on service pages, with tests                                                      |
| 10 | Ginkgo suite for `internal/compile`: one spec per rule with a fixture that must fail                                                  |
| 11 | Golden test of the compiled thin slice (8 services, 9 commands, 12 events, 9 queries, 3 variants, 81 edges)                           |
| 12 | `docs/MODELING_GUIDE.md` (T02), generated rule table included                                                                         |
| 13 | Tests for `catalogbuild` beyond the smoke test: role derivation, message owners, flow step chains                                     |
| 14 | Upstream note to go-cqrs-lite: `FlowStepRef = Ref` forces service ids through `MessageID`                                             |
| 15 | Remove the tracked 9 MB spike binary (`binary-check` finding) from the index while keeping the file locally                           |
| 16 | Rebuild and reinstall the buildflow binary (preflight freshness warning, BuildFlow#81 PATH check included)                            |
| 17 | VACUUM the 1.30 GB buildflow state DB                                                                                                 |
| 18 | Decide on the `cqrs-htmx` library-policy warning: this repo serves no hypermedia UI, so suppress or act                               |
| 19 | `docs/status` archive ritual: the live-report count is over the cadence limit; archive the oldest                                     |
| 20 | Harvest this report's (f) list into `TODO_LIST.md` (docs-health HARVEST)                                                              |
| 21 | Update `AGENTS.md`: it still mentions `lifecycle` and `erp-graph` zero times while rule G20 and the CLI exist                         |
| 22 | `flake.nix` and CI workflow (T01 remainder): nothing pins the toolchain yet                                                           |
| 23 | C rules C70 to C76 and G00 into `compile.Rules` so `erp-graph rules` lists them                                                       |
| 24 | Split `compile/scenarios.go` and `compile/services.go` under the 300-line limit                                                       |
| 25 | Move the schema generator from `/tmp` into the repo and grow `schemas/common/definitions.json`                                        |
| 26 | Bring the five living documents true in one step: AGENTS, README, VISION, TODO_LIST, DOMAIN_LANGUAGE                                  |
| 27 | Lifecycle, saga and ownership graph views (T09/T26) on top of the compiled model                                                      |
| 28 | Determinism gate for the generated catalog tree (the v4 D2 export is map-ordered; sort before comparing)                              |
| 29 | Answer the three open questions of the 2026-11-26 report (Q6 licence, Q8 browser check, question 2 direction fix)                     |
| 30 | T11 to T17: model the rest of the transaction spine, 15 contexts, after the modeling guide exists                                     |

Items 31 to 50 are ROADMAP fuel, not commitments: rings 2 and 3 (T19 to T24), the schema audit
(T25), publishing and feedback (T27), the Lean leg as an optional gate on the thin slice
(2026-12-11 spike proposal), GFL 2.0 codemod (D6), and the SAP-plus-Celonis ambition items in
`ROADMAP.md`.

## 7. g) Questions I cannot figure out myself

1. **Was `addDecisions` meant to add ADRs and custom docs?** catalog/v4 has no resource for
   `model.Decisions` or `model.Triggers`, and the only unconsumed `Options` fields were
   `ADRs` and `Docs`, so I registered those under a renamed `addDocs`. If the original intent was
   something else (a decision/trigger page of its own?), the name and body need to change — and
   the long-term home of decision and trigger scenarios in the catalog needs a ruling.
2. **Should I finish the remaining fix leg in this session now** (ruff, `go mod tidy`, the
   `catalogbuild` smoke test, golangci-lint, the buildflow re-run), or stop here and wait, as
   instructed?
3. **Is the `scripts/plan/plan_data.py` rewrite yours or another session's?** It was committed at
   16:26 with +92/-34 and holds +390/-25 more uncommitted at report time. I have not touched it;
   if it is another agent's live work, I will keep off `scripts/plan/` entirely.
