# TODO_LIST

The living record. The plans are snapshots:

- Task plan, current: `docs/planning/2026-11-25_21-22_SUPERB-erp-blueprint-full-plan.md` (31 tasks, 181 fine tasks)
- Design and evidence: `docs/planning/2026-11-25_19-45-SUPERB-erp-blueprint-pareto-execution-plan.html`
- Vision: `VISION.md`

Tick an item when it is done. Keep the IDs: the plans refer to them. Minutes come from
`python3 scripts/plan/render_plan.py --counts`. After editing this file run
`python3 scripts/plan/render_plan.py --check-todo`.

## M0 Foundations

- [ ] **T01 Repo foundation**: Skeleton, living docs and a flake that lint and format from day one. partial: README, VISION, AGENTS and the domain language exist. Missing: flake, dprint config, CI, `cmd/`, `internal/`, `schemas/`. _~54 min_
- [ ] **T02 Modeling guide: the CQRS profile for GFL 1.0** (after T01): One documented way to write a context that agents can follow in parallel. partial: the rules are in the HTML plan, section 05, and in AGENTS.md. Missing: the standalone guide. _~78 min_
- [ ] **T03 Manifest and message universe format** (after T01): blueprint.yaml and schemas/ defined, validated, versioned. _~39 min_
- [ ] **T04 GFL in the toolchain** (after T01): Pinned gfl, merge step and validate gate run with one command. _~60 min_
- [x] **T28 Evidence and plan hygiene**: Spike, golden output and plan data live in the repo; reports are reproducible. done 2026-11-25. _~42 min_
- [ ] **T29 Browser check of HTML reports**: The plan was seen rendered once and what looked wrong was fixed. blocked on Q8: Firefox is blocked in yolo mode. _~30 min_
- [ ] **T30 README get started from a clean clone**: The README commands work for someone without this machine's state. _~30 min_

## M1 Thin slice end to end

- [ ] **T05 Thin slice model** (after T02, T04): SalesOrders, Inventory and the Order to Cash flow modeled. partial: the seed validates (6 features, 9 scenarios). Missing: rejection branch on SalesOrder, saga compensation, OrderHistory, third variant. _~57 min_
- [ ] **T06 Compiler core** (after T03, T05): Causal model, GFL JSON front end and profile linter. _~82 min_
- [ ] **T07 Catalog build** (after T06): Causal model to catalog/v4 Builder to the existing exporters. _~72 min_
- [ ] **T08 Gates** (after T07): Linter zero findings, warnings included, and a green site build on every change. _~54 min_
- [ ] **T09 Graph views v1** (after T07): Five views rendered as SVG with one semantic palette. _~82 min_
- [ ] **T10 Catalog polish** (after T08): A catalog a newcomer can read: landing page, guide, ADRs. _~60 min_

## M2 Transaction spine

- [ ] **T11 Customers and Products** (after T10): Customer management and product master with pricing. _~72 min_
- [ ] **T12 Invoicing** (after T10): Invoices, credit notes, delivery, dunning, AR ledger. _~62 min_
- [ ] **T13 Treasury** (after T10): Bank accounts, payments, statements, cash position. _~52 min_
- [ ] **T14 Purchasing and Suppliers** (after T10): Requisition to purchase order, supplier master. _~52 min_
- [ ] **T15 General Ledger and Accounts Payable** (after T10): Chart of accounts, journal entries, periods, supplier invoices. _~64 min_
- [ ] **T16 Platform spine A** (after T10): Identity and access, approvals, notifications. _~80 min_
- [ ] **T17 Platform spine B** (after T10): Configuration, analytics and the inventory read side. _~76 min_
- [ ] **T18 Cross context flows and check rules v2** (after T11, T12, T13, T14, T15, T16, T17): Order to cash end to end, plus the five structural check rules. _~82 min_
- [ ] **T31 Upstream issue drafts** (after T28): Five drafts ready to file, each with evidence from this repo. _~66 min_

## M3 Full ERP breadth

- [ ] **T19 Logistics and Quality** (after T18): Shipments, picks, warehouse tasks, inspections. _~64 min_
- [ ] **T20 Manufacturing and inventory depth** (after T18): Work orders, routing, MRP, stock transfers and counts. _~44 min_
- [ ] **T21 Fixed Assets, Tax and Controlling** (after T18): Asset lifecycle, tax base and declaration, cost allocation. _~84 min_
- [ ] **T22 Budgeting and Projects and Services** (after T18): Budget checks, project billing, expenses. _~64 min_
- [ ] **T23 Workforce and Documents** (after T18): Employees, contracts, payroll, document generation. _~68 min_
- [ ] **T24 Audit and Integration** (after T18): Audit trail, erasure, webhooks, EDI and Peppol intake. _~64 min_
- [ ] **T25 Universe schemas and examples** (after T19, T20, T21, T22, T23, T24): Every message has a schema and an example payload. _~72 min_
- [ ] **T26 Graph views v2, ADR set, ubiquitous language** (after T18): Lifecycle and saga graphs, ownership map, twelve ADRs, language per domain. _~72 min_

## M4 Publish and feed back

- [ ] **T27 Publish and feed back** (after T25, T26): Static site, hub recipe, final upstream packs, leg C verdict. _~76 min_

## Where the status report items went

Source: `docs/status/2026-11-25_21-00_vision-and-plan-delivered-pipeline-proven-build-not-started.md`.

| Item                                                       | Now lives in | State         |
| ---------------------------------------------------------- | ------------ | ------------- |
| N01 Move the spike into the repo                           | T28          | done          |
| N02 Commit the plan data and generator                     | T28          | done          |
| N03 Screenshot the plan in a browser                       | T29          | blocked on Q8 |
| N04 Add a LICENSE file                                     | Q6           | open          |
| N05 Commit the spike's EventCatalog tree                   | T28          | done          |
| N06 Draft the upstream issue for `catalog/v4`              | T31          | open          |
| N07 Draft the upstream issues for GFL                      | T31          | open          |
| N08 Add the amendment time to the plan                     | T28          | done          |
| N09 Run the README get started commands from a clean clone | T30          | open          |
| N10 Confirm or rename `erp-graph` and `ERP Blueprint`      | Q7           | open          |

## Decisions only the owner can make

- [ ] **Q1** Approve the plan as written? Recommendation: Yes. Unblocks: T01 onwards.
- [ ] **Q2** Is catalog/v4 the compile target, not a writer in this repo? Recommendation: Yes. Unblocks: T07.
- [ ] **Q3** GFL: shore 1.0 or pivot to 2.0? Recommendation: 2.0. Unblocks: T02, T06.
- [ ] **Q4** Where is the catalog site published, and may it be public? Recommendation: Own static site first, hub second. Unblocks: T08, T27.
- [ ] **Q5** Does the code leg get a spike? Recommendation: Only in T27. Unblocks: T27.
- [ ] **Q6** Which license does this repo get? Recommendation: Owner's choice. Unblocks: Publishing, hub onboarding.
- [ ] **Q7** Keep the names erp-graph and ERP Blueprint? Recommendation: Keep until T06. Unblocks: T06.
- [ ] **Q8** Allow headless Firefox for screenshots, or run that step in normal mode? Recommendation: Allow for this repo. Unblocks: T29.
