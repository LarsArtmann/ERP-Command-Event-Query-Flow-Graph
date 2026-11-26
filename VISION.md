# Vision

_A complete CQRS and event sourced ERP as one model, from which the best command, event, query and
flow graphs and a superb EventCatalog are derived, never drawn or copied by hand._

## The one sentence

Model the whole ERP once, in text, in a language a machine can check, and derive every picture and
every documentation page from it.

## Why this exists

1. **Diagrams rot, catalogs drift.** Architecture knowledge that lives in a drawing tool or in
   hand written pages is wrong a week later. Knowledge that is generated from a checked model is
   only as wrong as the model.
2. **GFL needs a real test.** GFL has a sound idea, causal contracts between commands, events,
   queries and flows, proven so far on a counter and a three step saga. Whether it is worth
   building is an open decision. A full ERP is the honest test.
3. **An ERP blueprint is reusable.** Orders, invoices, treasury, inventory and customer management
   are the same problem in every company. A checked blueprint of one is a head start for every
   project that builds one.

## What we build

| Artifact        | What makes it superb                                                                                                                                                                                                                  |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **The model**   | Complete: every bounded context a full ERP needs. Consistent: one documented profile, enforced by a linter, so a hundred services written by different agents read the same. Checked: every flow hop is a declared edge.              |
| **The graphs**  | Purposeful: nine views, each answering one question. Readable at ERP scale: no hairball, one semantic palette everywhere, identical to the palette in the catalog. Deterministic: a diff of the model is a diff of the graph.         |
| **The catalog** | An EventCatalog v5 site that lints clean at full severity and builds green. Every message has an owner, a summary, a schema and an example. A newcomer reaches any answer in three clicks. AI tools get `llms.txt` and `schemas.txt`. |

## The architecture in one paragraph

GFL files are the source of truth, one per bounded context. A small compiler in this repo turns
them into a causal model with five node kinds (command, event, query, actor or system, flow) and
five edge kinds (produces, triggers, projects, submits, observes). That model is compiled into
go-cqrs-lite's existing `catalog/v4` builder, whose exporters already write EventCatalog, D2 and
an architecture page. Payloads live once, as JSON Schema per message. The language stays in GFL,
the exporters stay in go-cqrs-lite, and this repo holds only the model and the compiler.

This was proven on 2026-11-25 with a spike on six services, kept in the repo with golden output: a model only catalog exported
34 EventCatalog files, a D2 diagram and an architecture page, and `@eventcatalog/core 5.18.1` built
168 pages with link validation green.

## Principles

1. **One source of truth.** Nothing is written twice. An edge is declared once, by the side that
   emits it. A payload is declared once, as a schema.
2. **The model is text, the artifacts are derived.** No hand edited SVG, no hand written catalog page.
3. **Gates before content.** No context is modeled before the pipeline can turn it into a lint
   clean catalog and a graph.
4. **Reuse the exporters.** A new EventCatalog writer here would be a split brain. Gaps are
   proposed upstream, with the spike as evidence.
5. **CQRS and event sourcing are the vocabulary.** Aggregates decide, sagas and policies react,
   projections read, gateways face actors. Nothing about storage, transports or deployment.
6. **Honest numbers.** Counts in every document come from one data set. Targets are labeled as targets.
7. **Ready for GFL 2.0, not blocked by it.** The profile used today mirrors the 2.0 ontology one
   to one, so ratifying 2.0 changes the front end only.

## Scope

The ERP has 27 bounded contexts in 6 groups. Ring 1 is the transaction spine and is modeled first.

| Group           | Contexts (ring)                                                                                                                                   |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| Sell            | Customers (1), Products (1), SalesOrders (1)                                                                                                      |
| Buy             | Suppliers (1), Purchasing (1)                                                                                                                     |
| Operate         | Inventory (1), Logistics (2), Manufacturing (2), Quality (2)                                                                                      |
| Finance         | Invoicing (1), Treasury (1), GeneralLedger (1), AccountsPayable (1), FixedAssets (2), Tax (2), Controlling (2), Budgeting (2)                     |
| People and Work | ProjectsAndServices (2), Workforce (3)                                                                                                            |
| Platform        | IdentityAndAccess (1), Approvals (1), Notifications (1), Configuration (1), Analytics (1), Documents (2), AuditAndCompliance (3), Integration (3) |

Targets, to be calibrated on the thin slice:

| Measure          | Target | Basis                                                                                 |
| ---------------- | ------ | ------------------------------------------------------------------------------------- |
| Bounded contexts | 27     | 15 in ring 1, 9 in ring 2, 3 in ring 3                                                |
| Services         | 137    | 47 aggregates, 10 sagas, 10 policies, 39 projections, 26 gateways, 5 external systems |
| Commands         | 235    | 5 per aggregate                                                                       |
| Events           | 255    | 5 per aggregate, 2 progress events per saga                                           |
| Queries          | 117    | 3 per projection                                                                      |
| Business flows   | 39     | order to cash, purchase to pay, record to report, and 36 more                         |
| ADRs             | 12     | event sourcing, sagas, outbox, gapless numbers, money, and more                       |

The end to end flows that tie the contexts together: Order to Cash, Purchase to Pay, Record to
Report, Plan to Produce, Request to Service, Hire to Retire, Acquire to Retire.

## Success criteria

- [ ] `gfl validate` on the merged model exits 0, with the event drift gate.
- [ ] The profile linter has zero findings.
- [ ] `@eventcatalog/linter` has zero findings at full severity on the plain reference tree.
- [ ] `npx eventcatalog build` is green with link validation.
- [ ] Every one of the 39 flows has typed steps and every hop is a declared edge.
- [ ] Every message has an owner, a summary, a schema and an example.
- [ ] Nine graph views render from the model with no manual edits.
- [ ] Two builds from one commit are byte identical.

## Non goals

- **Not a running ERP.** There is no business logic, no runtime, no storage. Executable skeletons
  through `typespec-eventsourcing` are an optional later leg, behind a spike verdict: that emitter
  cannot express order lines, money or sagas today.
- **No new language.** GFL is the language. This repo documents a profile on top of GFL 1.0 and
  feeds evidence back.
- **No new exporter.** EventCatalog, D2 and AsyncAPI output come from go-cqrs-lite.
- **No drawing.** Graphs are generated. Curated diagrams are generated too.

## Stages

| Stage                    | Outcome                                                                                       |
| ------------------------ | --------------------------------------------------------------------------------------------- |
| M0 Foundations           | Repo, modeling guide, manifest and schema format, GFL in the toolchain                        |
| M1 Thin slice end to end | Order to cash slice through the whole pipeline, linter clean, site green, five graph views    |
| M2 Transaction spine     | Sell, buy, finance and platform ring 1 contexts, the three core flows, structural check rules |
| M3 Full ERP breadth      | Rings 2 and 3, schemas for every message, lifecycle and saga graphs, twelve ADRs              |
| M4 Publish and feed back | Static site, hub recipe, requirement packs for GFL and go-cqrs-lite                           |

## Decisions needed

| #  | Question                             | Recommendation                               |
| -- | ------------------------------------ | -------------------------------------------- |
| Q1 | Approve the plan as written?         | Yes                                          |
| Q2 | Is `catalog/v4` the compile target?  | Yes                                          |
| Q3 | GFL: shore 1.0 or pivot to 2.0?      | 2.0. The ERP needs exactly its ontology      |
| Q4 | Where is the catalog site published? | Own static site first, hub onboarding second |
| Q5 | Does the code leg get a spike?       | Only in the last task                        |

## Where to read more

- [Task plan](docs/planning/2026-11-25_21-22_SUPERB-erp-blueprint-full-plan.md): 31 tasks, 181 fine tasks of 12 minutes at most, Pareto tiers, execution graph.
- [Design and evidence record](docs/planning/2026-11-25_19-45-SUPERB-erp-blueprint-pareto-execution-plan.html): verified inputs, architecture, ERP map, modeling profile, risks, the EventCatalog amendment.
- [Domain language](docs/DOMAIN_LANGUAGE.md).
- [Task list](TODO_LIST.md).
