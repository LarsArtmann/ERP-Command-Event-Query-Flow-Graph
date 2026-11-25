# TODO_LIST

Harvested from the plan on 2026-11-25 19:45 CET. This file is the living record; the plan is the snapshot:

- Plan: `docs/planning/2026-11-25_19-45-SUPERB-erp-blueprint-pareto-execution-plan.html`
- Vision: `VISION.md`

Tick an item here when it is done. Keep IDs: the plan refers to them.

## M0 Foundations

- [ ] **T01 Repo foundation**: Skeleton, living docs and flake that lint and format from day one. _~60 min_
- [ ] **T02 Modeling guide: the CQRS profile for GFL 1.0** (after T01): One documented way to write a context that agents can follow in parallel. _~90 min_
- [ ] **T03 Manifest and message universe format** (after T01): blueprint.yaml and schemas/ defined, validated, versioned. _~45 min_
- [ ] **T04 GFL in the toolchain** (after T01): Pinned gfl, merge step and validate gate run with one command. _~75 min_

## M1 Thin slice end to end

- [ ] **T05 Thin slice model** (after T02, T04): SalesOrders, Inventory and the Order to Cash flow modeled. _~60 min_
- [ ] **T06 Compiler core** (after T03, T05): Causal model, GFL JSON front end and profile linter. _~100 min_
- [ ] **T07 Catalog build** (after T06): Causal model to catalog/v4 Builder to the existing exporters. _~90 min_
- [ ] **T08 Gates** (after T07): Linter zero findings, warnings included, and a green site build on every change. _~60 min_
- [ ] **T09 Graph views v1** (after T07): Five views rendered as SVG with one semantic palette. _~100 min_
- [ ] **T10 Catalog polish** (after T08): A catalog a newcomer can read: landing page, guide, ADRs. _~75 min_

## M2 Transaction spine

- [ ] **T11 Customers and Products** (after T10): Customer management and product master with pricing. _~75 min_
- [ ] **T12 Invoicing** (after T10): Invoices, credit notes, delivery, dunning, AR ledger. _~67 min_
- [ ] **T13 Treasury** (after T10): Bank accounts, payments, statements, cash position. _~57 min_
- [ ] **T14 Purchasing and Suppliers** (after T10): Requisition to purchase order, supplier master. _~57 min_
- [ ] **T15 General Ledger and Accounts Payable** (after T10): Chart of accounts, journal entries, periods, supplier invoices. _~68 min_
- [ ] **T16 Platform spine A** (after T10): Identity and access, approvals, notifications. _~83 min_
- [ ] **T17 Platform spine B** (after T10): Configuration, analytics and the inventory read side. _~79 min_
- [ ] **T18 Cross context flows and check rules v2** (after T11, T12, T13, T14, T15, T16, T17): Order to cash end to end, plus the five structural check rules. _~100 min_

## M3 Full ERP breadth

- [ ] **T19 Logistics and Quality** (after T18): Shipments, picks, warehouse tasks, inspections. _~68 min_
- [ ] **T20 Manufacturing and inventory depth** (after T18): Work orders, routing, MRP, stock transfers and counts. _~49 min_
- [ ] **T21 Fixed Assets, Tax and Controlling** (after T18): Asset lifecycle, tax base and declaration, cost allocation. _~87 min_
- [ ] **T22 Budgeting and Projects and Services** (after T18): Budget checks, project billing, expenses. _~68 min_
- [ ] **T23 Workforce and Documents** (after T18): Employees, contracts, payroll, document generation. _~72 min_
- [ ] **T24 Audit and Integration** (after T18): Audit trail, erasure, webhooks, EDI and Peppol intake. _~68 min_
- [ ] **T25 Universe schemas and examples** (after T19, T20, T21, T22, T23, T24): Every message has a schema and an example payload. _~90 min_
- [ ] **T26 Graph views v2, ADR set, ubiquitous language** (after T18): Lifecycle and saga graphs, ownership map, twelve ADRs, language per domain. _~90 min_

## M4 Publish and feed back

- [ ] **T27 Publish and feed back** (after T25, T26): Static site, hub recipe, upstream requirement packs, leg C verdict. _~85 min_

## From the status report 2026-11-25 21:00

New items, not part of the 27 plan tasks. Source: `docs/status/2026-11-25_21-00_vision-and-plan-delivered-pipeline-proven-build-not-started.md`.

- [ ] **N01 Move the spike into the repo** with a README and its exact commands. Today it lives only in `/tmp/erp-plan/spike/`.
- [ ] **N02 Commit the plan data and generator** so every count can be recomputed. Today it lives only in `/tmp/erp-plan/gen/`.
- [ ] **N03 Screenshot the plan in a browser** and fix what looks wrong. Firefox was blocked when the plan was written.
- [ ] **N04 Add a LICENSE file.** Needs the owner's choice.
- [ ] **N05 Commit the spike's EventCatalog tree** as the golden output for the seed model.
- [ ] **N06 Draft the upstream issue for `catalog/v4`**: honor direction for commands and queries, add message triggers.
- [ ] **N07 Draft the upstream issues for GFL**: domain qualified module path and a tag, `Import` resolution.
- [ ] **N08 Add the amendment time to the plan.**
- [ ] **N09 Run the README get started commands from a clean clone.**
- [ ] **N10 Confirm or rename** `erp-graph` and `ERP Blueprint`.

## Owner decisions

- [ ] Q1 Approve the plan as written.
- [ ] Q2 Confirm `catalog/v4` as the compile target.
- [ ] Q3 GFL: v1 shore or 2.0 pivot (recommendation: 2.0).
- [ ] Q4 Where the catalog site is published.
- [ ] Q5 Whether leg C (typespec-eventsourcing) gets a spike in T27.
