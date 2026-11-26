# Spike: a model only catalog through go-cqrs-lite `catalog/v4`

Research evidence, not product code. Written 2026-11-25 during the planning session to answer one
question before the plan relied on it:

> Can a catalog be built from a model, with no Go message types, and exported with the existing
> go-cqrs-lite exporters into something EventCatalog v5 accepts?

Answer: yes. The EventCatalog tree, the D2 diagram and the architecture page were written, the
linter ran, and `@eventcatalog/core 5.18.1` built the tree into 168 pages.

## What it does

`main.go` builds one catalog by hand for six services of the thin slice (two aggregates, one saga,
one projection, one gateway, plus a flow), using the `catalog/v4` builder:

- `CommandFromSchema`, `EventFromSchema`, `QueryFromSchema` take a schema struct. No Go message types.
- Events honor `Direction`. Commands and queries do not: they always land under `receives` of the
  service they are registered on. That is the exporter direction gap the plan carries.
- It writes the default EventCatalog tree, a plain reference tree for the linter, `catalog.d2` and
  `architecture.html`.

## Run it

```sh
cd docs/research/spikes/2026-11-25_catalog-v4-model-only
go run . /tmp/spike-out
```

Then, with Node.js 22 or newer:

```sh
cd /tmp/spike-out/eventcatalog
npm install
npx eventcatalog build
node node_modules/@eventcatalog/linter/dist/cli/index.js ../eventcatalog-lint
```

## Expected output

| Path                 | Files    | Verified                                                            |
| -------------------- | -------- | ------------------------------------------------------------------- |
| `eventcatalog/`      | 22       | `eventcatalog build`: exit 0, 168 pages, link validation green      |
| `eventcatalog-lint/` | 34       | linter 1.4.0 at full severity: 35 problems (24 errors, 11 warnings) |
| `catalog.d2`         | 35 edges | content stable, edge order not stable                               |
| `architecture.html`  | 1        | byte identical across three runs                                    |

The 35 linter problems are content gaps in the spike's input, not exporter defects: events, queries
and flows without owners, events without a schema, teams without a summary. They are the quality bar
the real compiler has to meet from the first commit.

## Golden copies

`golden/` holds one run. Compare with it after a change to the spike or to `catalog/v4`:

```sh
go run . /tmp/spike-out
diff -r /tmp/spike-out/eventcatalog-lint golden/eventcatalog-lint
diff -r /tmp/spike-out/eventcatalog golden/eventcatalog
cmp /tmp/spike-out/architecture.html golden/architecture.html
sort /tmp/spike-out/catalog.d2 | diff - <(sort golden/catalog.d2)
```

`catalog.d2` must be compared sorted. `catalog/v4 v4.15.1` emits its cross service edges by
iterating a Go map (`d2/connections.go:149`), so the order changes between runs. Three runs on
2026-11-25: two identical, one with 6 edges in a different place. Sorted, all three are identical.
The EventCatalog trees and `architecture.html` were identical in all three runs.

`eventcatalog.config.js` gains a `tsd` line when `eventcatalog build` runs. That is the EventCatalog
CLI editing the file, not the exporter.

## What it does not prove

- Scale. Six services, not 137.
- Nested domains, ADR export, data products, the hub merge.
- That EventCatalog's own semantics agree with the exporter on command and query direction. They do
  not. See the plan's amendment.

## Not kept

`node_modules/`, `dist/` and `package-lock.json` from the build were not copied into the repo.
