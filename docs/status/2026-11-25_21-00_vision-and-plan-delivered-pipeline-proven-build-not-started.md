# Status report: vision and plan delivered, pipeline proven, build not started

**As of:** 2026-11-25 21:00 CET, HEAD `eccacd2`, working tree clean.
**Session:** 2026-11-25, about 19:00 to 21:00. One session. No code was written for the product.

## Scope line: what this report verified, and what it did not

**Verified in this session, by command:**

| Claim                   | Command and result                                                                                                                                                               |
| ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Seed model is valid GFL | `gfl validate` on the concatenated seed: `is valid: 6 features, 9 scenarios`. Binary built from `../graph-features-language` at 19:07.                                           |
| GFL is single document  | `gfl validate model/sell/sales-orders.gfl` fails: `relationship target is not declared in this document`. The merged file passes.                                                |
| Event drift gate        | `gfl validate build.gfl --events-file partial.json` exits 2 and names 4 unknown events.                                                                                          |
| GFL baseline export     | `gfl export eventcatalog` on the seed: `Exported 11 EventCatalog resources` (6 services, 5 events).                                                                              |
| GFL graph               | `gfl parse` on the seed: one DOT graph, 7 edges.                                                                                                                                 |
| GFL not importable      | `go list -m -versions gfl-lang`: `malformed module path "gfl-lang": missing dot`.                                                                                                |
| catalog module tag      | `go list -m -versions github.com/larsartmann/go-cqrs-lite/catalog/v4`: latest `v4.15.1`.                                                                                         |
| Pipeline proof          | `go build ./v2 && ./spike out2` in `/tmp/erp-plan/spike`: wrote an EventCatalog tree (34 files on the first run), `catalog.d2`, `architecture.html`.                             |
| EventCatalog toolchain  | `npm install` resolved `@eventcatalog/core` to 5.18.1, linter 1.4.0.                                                                                                             |
| Site builds             | `npx eventcatalog build`: exit 0, `168 page(s) built in 24.36s`, link validation green.                                                                                          |
| Linter runs             | Linter 1.4.0 at full severity on the spike tree: `35 problems (24 errors, 11 warnings)`.                                                                                         |
| Plan HTML integrity     | Python `html.parser`: 0 unclosed tags, 0 mismatches, 20 anchors all resolve, 0 duplicate ids, 0 placeholders. File is 180 KB.                                                    |
| Diagrams                | 3 SVGs rendered with `d2 --layout=elk`. PNG previews viewed: pipeline 1077x1782, ERP map 1661x1975, execution graph 1082x2102.                                                   |
| Broken history          | `git show ad0c233:<plan>`: 2 unrendered braces, 3 double escaped entities, execution graph viewBox `0 0 8045 2645`, 6 stray diagram files. `git show eccacd2:<plan>`: all clean. |

**NOT verified, and why:**

- **The plan was never seen in a browser.** Firefox is blocked in yolo mode. Whether the inline diagrams scale, whether the light diagrams sit well on the dark page, and whether text is legible at page width are unknown.
- **The spike was run once and is not in the repo.** It exists only in `/tmp/erp-plan/spike/`. Not re-run. Lost on the next tmp cleanup.
- **EventCatalog v5 semantics rest on a subagent report.** It read the docs source at commit `8140a7c`. I did not open those files myself.
- **GFL and typespec-eventsourcing internals rest on two subagent read throughs.** I ran only the GFL commands listed above.
- **The plan's counts come from a script that is not in the repo.** `/tmp/erp-plan/gen/gen.py`. Recounting later means rewriting it.
- **No formatter or linter ran on any file.** The repo has no flake, no dprint config, no CI, no tests.
- **No catalog was exported from the real compiler.** There is no compiler. The spike built its catalog by hand in Go.

## a) FULLY DONE

Committed and verifiable at `eccacd2`.

| #  | What                                                                                                                                                    | Evidence                                              |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| 1  | `README.md`: what, why, how, honest status, get started, layout, credits                                                                                | tracked in HEAD                                       |
| 2  | `VISION.md`: vision, why, three artifacts, architecture, 7 principles, scope table, target counts, 8 success criteria, non goals, 5 stages, 5 decisions | tracked in HEAD                                       |
| 3  | Plan HTML, 19 sections plus a dated amendment                                                                                                           | 20 anchors resolve, 0 placeholders, parse clean       |
| 4  | Three diagrams with D2 sources under `docs/architecture-understanding/`                                                                                 | rendered, PNG previews checked                        |
| 5  | `TODO_LIST.md`: 27 tasks in 5 milestones, minutes, dependencies, 5 owner decisions                                                                      | tracked in HEAD                                       |
| 6  | `AGENTS.md`: 6 decisions, verified facts, GFL traps, profile in five lines, conventions                                                                 | 116 lines                                             |
| 7  | `docs/DOMAIN_LANGUAGE.md`: modeling, graph and ERP terms                                                                                                | 84 lines                                              |
| 8  | Seed model, 3 GFL files: `model/sell/sales-orders.gfl`, `model/operate/inventory.gfl`, `model/flows/order-to-cash.gfl`                                  | `gfl validate`: valid, 6 features, 9 scenarios        |
| 9  | Pipeline proven end to end on 6 services                                                                                                                | spike: export, linter, `eventcatalog build` 168 pages |
| 10 | Plan amendment with six verified EventCatalog v5 facts                                                                                                  | section "Amendment" in the plan                       |

## b) PARTIALLY DONE

| Task                                  | Works now                                                | Open                                                                                                    | Blocker | Effort |
| ------------------------------------- | -------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------- | ------ |
| T01 Repo foundation                   | README, VISION, AGENTS, TODO_LIST, domain language exist | `flake.nix`, dprint config, CI skeleton, `cmd/`, `internal/`, `schemas/`, LICENSE                       | none    | M      |
| T02 Modeling guide                    | Profile documented in plan section 05 and in AGENTS.md   | Standalone guide with worked example, anti patterns, rule to lint mapping                               | none    | M      |
| T05 Thin slice model                  | Seed validates: 2 contexts, 6 services, 2 flow variants  | Rejection branch on `SalesOrder`, compensation in the saga, `OrderHistory`, third Order to Cash variant | none    | S      |
| Evidence for the plan's central claim | Spike ran green once                                     | Spike source and output are not in the repo                                                             | none    | S      |
| Single source for all counts          | Script computed every number consistently                | Script and data are not in the repo                                                                     | none    | S      |

## c) NOT STARTED

24 of 27 plan tasks. This is by design: the session was asked for a vision and a plan, and I did not start building.

| Tasks      | What is planned                                                                      | Why not started          |
| ---------- | ------------------------------------------------------------------------------------ | ------------------------ |
| T03, T04   | Manifest and schema format; GFL pinned in the toolchain with merge and validate gate | Waiting on plan approval |
| T06 to T10 | Compiler core, catalog build, gates, graph views v1, catalog polish                  | Waiting on plan approval |
| T11 to T18 | Transaction spine contexts, cross context flows, check rules v2                      | Depends on T10           |
| T19 to T26 | Rings 2 and 3, universe schemas, graph views v2, ADR set                             | Depends on T18           |
| T27        | Publish, hub recipe, upstream packs, leg C verdict                                   | Depends on T25 and T26   |
| none       | LICENSE file                                                                         | Owner decision           |
| none       | Any Go module, flake, CI or test                                                     | Part of T01              |

## d) TOTALLY FUCKED UP

| # | What is broken                                                                                                                                                                                                                                    | Severity                                                       | Root cause                                                                     | Mitigation                                                                                                         |
| - | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ |
| 1 | **43 minutes passed before the first file landed in the repo.** Directory created 18:59, first repo file 19:42. You had to intervene.                                                                                                             | Trust                                                          | I dispatched three research subagents and ran a spike before writing anything  | Done. Rule for next time: README and VISION skeleton in the first five minutes                                     |
| 2 | **Git history holds a broken plan.** Commit `ad0c233` (20:04) has unrendered `{len(CONTEXTS)}` in the hero, `&amp;rarr;` and `&amp;diams;` shown as text, an execution graph 8045 px wide with unreadable text, a pipeline diagram with literal ` | ` instead of line breaks, and 6 stray duplicate diagram files. | Low today, HEAD `eccacd2` is clean                                             | I spliced into the repo path before checking output, and the auto-commit daemon committed every intermediate state |
| 3 | **The spike is only in `/tmp/erp-plan/spike/`.** It is the only proof that the chosen architecture works.                                                                                                                                         | Medium                                                         | Treated as scratch                                                             | Move it into the repo with its commands                                                                            |
| 4 | **The plan generator is only in `/tmp/erp-plan/gen/`.** AGENTS.md says "recount with a script", and the script is not there. Re-running it would also overwrite any ticks in `TODO_LIST.md`.                                                      | Medium                                                         | Treated as scratch                                                             | Commit the data and the generator                                                                                  |
| 5 | **Nobody has seen the plan rendered.**                                                                                                                                                                                                            | Medium                                                         | Firefox blocked in yolo mode                                                   | Screenshot in normal mode, or open the file                                                                        |
| 6 | Hand counts were wrong twice: 138 services (real: 137), 75 flow variants (real: 71). The script caught both. Nothing wrong is in the repo.                                                                                                        | Low, process                                                   | Counting by hand                                                               | Keep the rule: counts only from the script                                                                         |
| 7 | The plan says "Planned 2026-11-25 19:45 CET". The final splice and the amendment happened up to 21:00. The amendment is dated by day only.                                                                                                        | Low                                                            | Fixed stamp chosen before the work finished                                    | Add the amendment time                                                                                             |
| 8 | Eight failed regeneration cycles from my own script bugs (deleted helper, missed f-strings, misplaced arguments, D2 reserved word `link`).                                                                                                        | Low, wasted time                                               | Patching a script with string surgery instead of rewriting the broken function | none needed                                                                                                        |
| 9 | The plan is 180 KB because each of the three diagrams embeds its own fonts.                                                                                                                                                                       | Low                                                            | D2 default                                                                     | Low priority                                                                                                       |

## e) WHAT WE SHOULD IMPROVE

| #  | Suboptimal pattern                                                                   | Impact                                    | Fix                                                                         |
| -- | ------------------------------------------------------------------------------------ | ----------------------------------------- | --------------------------------------------------------------------------- |
| 1  | Research before any visible output                                                   | 43 minutes, one angry intervention        | Write the README and VISION skeleton first, deepen after                    |
| 2  | Generated artifacts written straight into the repo                                   | Broken commits in history                 | Stage in `/tmp`, verify, copy once                                          |
| 3  | Proof code left in `/tmp`                                                            | Claims become unfalsifiable after cleanup | Every spike that backs a claim goes into `docs/research/` with its commands |
| 4  | Plan numbers from an uncommitted script                                              | Cannot recount, cannot regenerate         | Commit tasks and inventory as data, with the generator                      |
| 5  | HTML deliverables without a browser check                                            | The main artifact is unverified           | Get Firefox allowed for headless screenshots, or agree on another renderer  |
| 6  | Research subagent for EventCatalog ran about 100 minutes and reported after delivery | One errata item and one amendment         | Time-box research, or wait for it before writing claims that depend on it   |
| 7  | No golden output for the compiler                                                    | T07 has no target to diff against         | Commit the spike's EventCatalog tree as the expected output for the seed    |
| 8  | No formatter config                                                                  | Markdown style will drift across sessions | dprint config in T01                                                        |
| 9  | Provisional names: `erp-graph` for the compiler, `ERP Blueprint` for the system      | Renames get expensive later               | Confirm or rename before T06                                                |
| 10 | `TODO_LIST.md` is regenerated wholesale by the script                                | Ticks get lost                            | Generate from data only, or never regenerate after T01                      |

## f) Things to get done next

Ranked by impact. Effort: S under 30 min, M 30 min to 2 h, L over 2 h. Items marked N are new from this report and are appended to `TODO_LIST.md`.

| #  | Task                                                                                              | Impact   | Effort | Category      | ID      |
| -- | ------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- | ------- |
| 1  | Approve or reject the plan                                                                        | Critical | S      | Decision      | Q1      |
| 2  | Move the spike into the repo with a README and its exact commands                                 | Critical | S      | Documentation | N01     |
| 3  | Commit the plan data and generator so counts can be recomputed                                    | High     | S      | Quality       | N02     |
| 4  | Screenshot the plan in a browser and fix what looks wrong                                         | High     | S      | Quality       | N03     |
| 5  | Decide GFL: shore 1.0 or pivot to 2.0                                                             | Critical | S      | Decision      | Q3      |
| 6  | Finish T01: flake, dprint config, CI skeleton, directories                                        | High     | M      | Documentation | T01     |
| 7  | Add a LICENSE file                                                                                | High     | S      | Documentation | N04     |
| 8  | Write the modeling guide                                                                          | Critical | M      | Documentation | T02     |
| 9  | Pin GFL, add the merge step and the validate gate                                                 | Critical | M      | Feature       | T04     |
| 10 | Define the manifest and the message universe format                                               | High     | S      | Feature       | T03     |
| 11 | Finish the thin slice: rejection, compensation, `OrderHistory`, third variant                     | High     | S      | Feature       | T05     |
| 12 | Build the compiler core and the profile linter                                                    | Critical | L      | Feature       | T06     |
| 13 | Build the catalog step on `catalog/v4`                                                            | Critical | L      | Feature       | T07     |
| 14 | Commit the spike's EventCatalog tree as the golden output for the seed                            | High     | S      | Quality       | N05     |
| 15 | Add the gates: linter zero findings including warnings, site build green                          | Critical | M      | Quality       | T08     |
| 16 | Render graph views v1: system map, command, event, query, flow                                    | High     | L      | Feature       | T09     |
| 17 | Polish the catalog: config, landing, guide, three ADRs                                            | Medium   | M      | Documentation | T10     |
| 18 | Model Customers and Products                                                                      | High     | M      | Feature       | T11     |
| 19 | Model Invoicing                                                                                   | High     | M      | Feature       | T12     |
| 20 | Model Treasury                                                                                    | High     | M      | Feature       | T13     |
| 21 | Model Purchasing and Suppliers                                                                    | High     | M      | Feature       | T14     |
| 22 | Model General Ledger and Accounts Payable                                                         | High     | M      | Feature       | T15     |
| 23 | Model the platform spine A: identity, approvals, notifications                                    | High     | M      | Feature       | T16     |
| 24 | Model the platform spine B: configuration, analytics, inventory read side                         | High     | M      | Feature       | T17     |
| 25 | Cross context flows and check rules v2                                                            | High     | M      | Feature       | T18     |
| 26 | Model Logistics and Quality                                                                       | Medium   | M      | Feature       | T19     |
| 27 | Model Manufacturing and inventory depth                                                           | Medium   | M      | Feature       | T20     |
| 28 | Model Fixed Assets, Tax and Controlling                                                           | Medium   | M      | Feature       | T21     |
| 29 | Model Budgeting and Projects and Services                                                         | Medium   | M      | Feature       | T22     |
| 30 | Model Workforce and Documents                                                                     | Medium   | M      | Feature       | T23     |
| 31 | Model Audit and Integration                                                                       | Medium   | M      | Feature       | T24     |
| 32 | Schemas and examples for every message                                                            | High     | M      | Feature       | T25     |
| 33 | Graph views v2, ADR set, ubiquitous language, architecture graph measurement                      | Medium   | M      | Feature       | T26     |
| 34 | Publish and feed back: site, hub recipe, upstream packs, leg C verdict                            | Medium   | M      | Feature       | T27     |
| 35 | Decide where the catalog site is published and whether it is public                               | Medium   | S      | Decision      | Q4      |
| 36 | Decide whether the code leg gets a spike                                                          | Low      | S      | Decision      | Q5      |
| 37 | Draft the upstream issue for `catalog/v4`: honor direction for commands and queries, add triggers | High     | M      | Documentation | N06     |
| 38 | Draft the upstream issues for GFL: module path and tag, `Import` resolution                       | High     | M      | Documentation | N07     |
| 39 | Add the amendment time to the plan                                                                | Low      | S      | Documentation | N08     |
| 40 | Run the README get started commands from a clean clone                                            | Low      | S      | Quality       | N09     |
| 41 | Confirm or rename `erp-graph` and `ERP Blueprint`                                                 | Low      | S      | Decision      | N10     |
| 42 | Later: map the check rules to EventCatalog fitness functions                                      | Low      | M      | Feature       | ROADMAP |

## g) Questions I cannot answer myself

1. **Which license does this repo get?** I tried: the repo has no LICENSE file. GFL is proprietary, go-cqrs-lite is MIT. A blueprint that documents a profile for a proprietary language could go either way. It unblocks publishing and hub onboarding.
2. **GFL: shore 1.0 or pivot to 2.0?** I tried: I read the owner agenda and the worth verdict evidence. Both record the verdict as yours and the evidence as advisory only. It decides which dialect the model is written in long term.
3. **Where is the catalog site published, and may it be public?** I tried: the hub needs a Forgejo mirror and a headless export. The fleet's website skill points at Firebase. Nothing tells me whether this blueprint is meant to be public or private. It decides the build target for T08 and T27.

## Update, 2026-11-25 21:30 CET

Appended, the report above is unchanged. Done since the report, verified by command:

- N01, N02, N05, N08 are done and now form task T28. The spike, its golden output, the plan data and
  the renderer are in the repo: `docs/research/spikes/2026-11-25_catalog-v4-model-only/` and
  `scripts/plan/`. `go run .` there reproduces the golden EventCatalog trees and `architecture.html`.
- One new verified fact: the D2 export of `catalog/v4 v4.15.1` is not stable across runs
  (`d2/connections.go:149` iterates a map). The EventCatalog trees and `architecture.html` are stable.
- The task plan has a second cut: `docs/planning/2026-11-25_21-22_SUPERB-erp-blueprint-full-plan.md`,
  31 tasks, 181 fine tasks of 12 minutes at most, with a mermaid and a D2 execution graph.
- Still open: N03 (now T29, blocked on Q8), N04 (Q6), N06 and N07 (T31), N09 (T30), N10 (Q7).
- `git push` is not possible: the repository has no remote.
