# AGENTS.md

Context for AI sessions. Enduring facts only: what this repo is, what was decided, what is true
about the upstream tools, and the traps.

## Read first

1. `VISION.md`: why, what, scope, success criteria.
2. `docs/planning/2026-11-25_21-22_SUPERB-erp-blueprint-full-plan.md`: the task plan. 31 tasks, 181 fine tasks, Pareto tiers, execution graph.
3. `docs/planning/2026-11-25_19-45-SUPERB-erp-blueprint-pareto-execution-plan.html`: the design and evidence record. Verified inputs, architecture, modeling profile, risks, the EventCatalog amendment. Its task lists are superseded.
4. `TODO_LIST.md`: what is open right now.
5. `model/sell/sales-orders.gfl`: the modeling profile by example.
6. `ROADMAP.md`: long-term direction. Holds the owner's ambition from 2026-12-10: an ERP built from this blueprint should be as good as SAP plus Celonis, with the open considerations for both halves.

## What this repo is

A complete CQRS and event sourced ERP, modeled once in GFL (one file per bounded context), and a
small compiler that turns the model into graphs and an EventCatalog v5 site.

Also in the repo: the spike that proved the pipeline
(`docs/research/spikes/2026-11-25_catalog-v4-model-only/`, with golden output) and the data behind
every count in the plans (`scripts/plan/plan_data.py`).

What it is not: a running ERP, a new language, a new exporter, a place for hand drawn diagrams.

## Decisions (change only with new evidence)

| #  | Decision                                                                                   | Because                                                                   |
| -- | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------- |
| D1 | GFL files under `model/` are the source of truth                                           | Hand written catalog pages drift                                          |
| D2 | Compile target is go-cqrs-lite `catalog/v4` and its exporters                              | Reuses a tested exporter; GFL's bridge freeze forbids new format adapters |
| D3 | GFL is consumed through its CLI (`gfl validate`, `gfl export json`) on the merged document | `gfl-lang` cannot be fetched as a Go module                               |
| D4 | Payloads are one JSON Schema per message under `schemas/`                                  | No runtime coupling                                                       |
| D5 | `typespec-eventsourcing` is an optional, gated leg                                         | It cannot express order lines, money or sagas today                       |
| D6 | Model in GFL 1.0 plus the profile now, codemod to GFL 2.0 when ratified                    | Nothing can be modeled until the GFL Q3 decision otherwise                |

## Verified facts (2026-11-25)

- GFL 1.0 has features, 8 relationship keywords with one constraint per target, scenarios, user
  stories, `Domain:` (no semantic effect) and `Import:` (never read). No commands, queries or flows.
- GFL validates one document. A target in another file fails, so the build merges
  `model/**/*.gfl` into one document first. The merged seed validates: 6 features, 9 scenarios.
- `gfl export eventcatalog` writes flat services and events only. On the seed: 11 resources.
- `gfl parse` writes one DOT graph with relationship keywords as edge labels. It skips validation
  and writes `<file>.dot` into the current directory unless `-o` is given.
- The event drift gate (`gfl validate --events-file`) exits 2 on unknown events, but reads only
  `events=` constraints, not scenario steps and not `commands=`.
- `go list -m -versions gfl-lang` fails: malformed module path. GFL has no tag; `gfl version`
  prints `dev`.
- go-cqrs-lite `catalog/v4` latest tag is `v4.15.1`. `CommandFromSchema`, `EventFromSchema`,
  `QueryFromSchema` build messages without Go message types.
- The exporter puts commands and queries under `receives` of the service they are registered on,
  even with `Direction: Sends`. Events honor direction.
- `@eventcatalog/core` resolves to 5.18.1 (the generated `package.json` pins `^5.9.1`), linter
  1.4.0. Core reads `domains/*/subdomains/*/index.mdx`: one nesting level.
- EventCatalog core is BSL 1.1, source available. Free use for LarsArtmann is recorded in the
  go-cqrs-lite `catalog/v4/README.md`.
- EventCatalog v5 semantics, read in the docs source at commit `8140a7c`: a command or query sits in
  `sends` of the service that dispatches it and in `receives` of the service that handles it. So the
  exporter direction gap above is a real defect, not a style choice.
- `receives[].triggers` with `condition` is EventCatalog's native causality edge: a received message
  causes the service to send other messages. `catalog/v4` has no field for it yet. It is the target
  for every `@trigger` scenario.
- Unknown frontmatter keys fail the EventCatalog build; custom keys need `x-`. A body or summary
  containing `<` or `{` is parsed as MDX and can break the build. EventCatalog needs Node.js 22.
- Linter defaults: owner and summary are errors, description and schema are warnings. The gate here
  is zero findings including warnings.
- The architecture graph is opt in (`visualiser.architectureGraph.enabled`) and unproven on very
  large catalogs. Core emits `ubiquitous-language.txt` from domain language files.
- `catalog/v4 v4.15.1` writes identical EventCatalog trees and `architecture.html` across runs. Its
  D2 export is not stable: `d2/connections.go:149` iterates a map, so edge order changes between
  runs. Sort D2 output before comparing or rendering it.

## GFL traps

- Block order inside a feature is fixed: metadata, `Description`, `Relationships`, scenarios.
  A `Relationships:` block after a `Scenario:` is a syntax error.
- One constraint per target, and one relationship line per (feature, type, target). A second
  `EmitsTo` to the same feature is a duplicate triple. List all messages of a kind in one constraint.
- Feature, domain and service ids are `[A-Za-z_][A-Za-z0-9_]*`. No dots, no hyphens.
- `@version: 2.5.0` unquoted is a lexer error. Quote versions.
- `#` comments work only between top level entries. Inside a feature they end up in the text.
- Only relationship keywords and step keywords are case insensitive. `Feature:`, `Scenario:`,
  `Description:`, `with` are case sensitive.
- An indented `@key:` line directly after an unquoted Description block is swallowed into the
  description.
- GFL is proprietary and marked unfree in its flake. A Nix build needs unfree packages allowed.
- Summaries and descriptions in the model must not contain `<` or `{`. They end up in MDX pages.

## Modeling profile in five lines

- One file per bounded context, opened by `Domain:` with `@description`, `@owner`, `@version`.
- One `Feature` per service with a required `@kind`: aggregate, saga, policy, projection, gateway, external.
- Relationships point at services, never at contexts. Declare an edge once, on the emitting side:
  `ListensFrom X with events=`, `EmitsTo X with commands=`, `ProvidesTo X with queries=`.
- Aggregates carry `@decision` scenarios (command dispatched, events recorded or command rejected).
  Sagas and policies carry `@trigger` scenarios (event observed, commands dispatched).
- A flow is a `@kind: "flow"` feature in `model/flows/`, one scenario per variant, every Then or And
  step a message step.

The full guide is task T02. Until it exists, the seed files and the plan's section 05 are the guide.

## Commands

Work today:

```sh
(cd ../graph-features-language && go build -o /tmp/gfl ./cmd/gfl)
cat model/sell/*.gfl model/operate/*.gfl model/flows/*.gfl > /tmp/erp.gfl
/tmp/gfl validate /tmp/erp.gfl
```

Planned, not built: `nix run .#catalog`, `nix run .#graphs`, `nix run .#check`.

- Plain `buildflow` is the canonical gate (`--dry-run --verbose` first); never overlap two
  full BuildFlow runs (SQLITE_BUSY on every checkpoint).

## Conventions

- The plan is a snapshot. Never rewrite it. Open work lives in `TODO_LIST.md`, task IDs unchanged.
- Every count in the docs comes from `scripts/plan/plan_data.py`. `python3 scripts/plan/render_plan.py --counts`
  prints the numbers, `--check-todo` verifies `TODO_LIST.md` carries every task and decision id, and a
  stamp argument rewrites the task plan. Never count by hand and never edit the plan tables by hand.
- Diagrams: D2 sources live in `docs/architecture-understanding/*.d2`. Render with
  `d2 --layout=elk in.d2 out.svg`. Never hand edit an SVG. `link` is a reserved word in D2:
  a shape named `link` breaks every edge that touches it.
- HTML reports: write a body fragment and splice it with the `html-report-kit` template. Plans use
  the dark template.
- The merged document is build output. Never commit it.
- Targets in the docs (235 commands, 255 events, 117 queries) are planning assumptions, not facts.

## Remotes (since 2026-11-26)

Forgejo-canonical (fleet pattern): `origin` =
`forgejo@evo-x2.home.lan:lars/ERP-Command-Event-Query-Flow-Graph.git`,
`github` = `git@github.com:LarsArtmann/ERP-Command-Event-Query-Flow-Graph.git`
is a PUBLIC Forgejo push mirror (8h + sync_on_commit, hand-attached at
creation; owned idempotently by `forgejo.canonicalRepos` in SystemNix from
the next deploy). Both repos PUBLIC. Push to `origin` first; the mirror
follows.
