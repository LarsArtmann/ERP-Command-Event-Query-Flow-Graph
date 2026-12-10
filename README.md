# ERP Command, Event, Query and Flow Graph

One model of a complete CQRS and event sourced ERP, written in [GFL](https://github.com/LarsArtmann/graph-features-language),
from which every graph and the whole [EventCatalog](https://eventcatalog.dev) are derived.

Nobody should ever draw an architecture diagram of an ERP by hand again. The order, invoice,
treasury, inventory and customer model lives in text, is checked by machines, and produces the
pictures and the catalog from that single text.

## What you get

| Artifact        | Content                                                                                                                                                                                                               |
| --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **The model**   | 27 bounded contexts, 137 services, 39 business flows, one file per context in `model/`                                                                                                                                |
| **The graphs**  | Nine views: system map, context map, command, event, query, flow, saga, lifecycle, ownership. Static SVG plus the interactive graph in the catalog                                                                    |
| **The catalog** | An EventCatalog v5 site: domains with ubiquitous language, services, commands, events, queries with schemas, typed flows, data stores, entities, ADRs, teams. Linter clean, build green, with `llms.txt` for AI tools |

## Why

- **Diagrams rot.** A picture cannot be validated, diffed or generated. Text can.
- **Catalogs drift.** Pages copied by hand stop matching the system on the day they are written.
- **An ERP is the hardest honest test.** Orders, invoices, treasury, inventory and customers have
  more moving parts, and more cross context flows, than any demo domain.

## How it works

```text
model/**/*.gfl  +  schemas/**  +  blueprint.yaml
        │  gfl validate, gfl export json
        ▼
   erp-graph  ── causal model (command, event, query, actor, flow)
        │
        ▼
   go-cqrs-lite catalog/v4  ── existing exporters, reused as is
        │
        ├── EventCatalog v5 site   ├── D2 and SVG graphs   ├── architecture.html
        ▼
   gates: linter zero findings · site build green · every flow hop is a declared edge
```

The language stays in GFL, the exporters stay in go-cqrs-lite. This repo holds the model and the
compiler between the two. Nothing is written twice.

## Status

**Planned, pipeline proven, execution not started** (2026-11-25).

- Done: the [vision](VISION.md), the [task plan](docs/planning/2026-11-25_21-22_SUPERB-erp-blueprint-full-plan.md)
  (31 tasks), the [design and evidence record](docs/planning/2026-11-25_19-45-SUPERB-erp-blueprint-pareto-execution-plan.html),
  the [task list](TODO_LIST.md), a validated thin slice of the model in `model/`.
- Proven by a spike that is in the repo: a model only catalog built with `catalog/v4 v4.15.1` exports
  a full EventCatalog tree; `@eventcatalog/core 5.18.1` builds it into 168 pages. One run is kept as
  golden output under `docs/research/spikes/`.
- Not built: the compiler, the graph views, the full ERP model, the published site.

## Get started

Read, in this order: [VISION.md](VISION.md), then the plan, then the model seed.

The seed validates today with a GFL binary built from the sibling repository:

```sh
(cd ../graph-features-language && go build -o /tmp/gfl ./cmd/gfl)
cat model/sell/*.gfl model/operate/*.gfl model/flows/*.gfl > /tmp/erp.gfl
/tmp/gfl validate /tmp/erp.gfl
```

The merge step is required: GFL 1.0 validates one document, so cross file references only
resolve after the files are concatenated.

Planned commands, not available yet:

```sh
nix run .#catalog   # EventCatalog tree and site build
nix run .#graphs    # graphs/*.svg
nix run .#check     # every gate from the plan
```

## Layout

```text
model/        the ERP, one GFL file per bounded context (the source of truth)
schemas/      one JSON Schema per message (planned)
docs/         plans, diagrams, domain language, the spike and its golden output
scripts/plan/ the data behind every count in the plans, and the renderer
VISION.md     why this exists and what superb means
TODO_LIST.md  what is open right now
ROADMAP.md    long-term direction and raw ideas
AGENTS.md     context for AI sessions
```

## Built on

- [graph-features-language](https://github.com/LarsArtmann/graph-features-language): the modeling language and its CLI.
- [go-cqrs-lite catalog/v4](https://github.com/LarsArtmann/go-cqrs-lite): the catalog model and the EventCatalog, D2, AsyncAPI, OpenAPI and architecture exporters.
- [EventCatalog](https://eventcatalog.dev) v5: source available under BSL 1.1. Free use for LarsArtmann is recorded in the go-cqrs-lite catalog README.
