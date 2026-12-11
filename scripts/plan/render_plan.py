"""Render the ERP blueprint plan and its execution graph from plan_data."""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from pathlib import Path

from plan_data import (
    AT_HEAD,
    CONTEXTS,
    DECISIONS,
    FLOWS,
    GRAPH_GROUPS,
    GRAPH_LABELS,
    GRID,
    KIND,
    LEAN_SPIKE,
    MAX_FINE_MINUTES,
    MINUTES_PER_SERVICE,
    OWNED,
    REPORTS,
    ROADMAP_ROUTING,
    ROUTING,
    SECOND_CUT,
    SHORT,
    TASKS,
    THIN,
    TIER_OF,
    TIERS,
)

# Fine tasks that are finished and were verified by a command, and fine tasks whose file or
# code exists and works on the thin slice but has no test. Both hold fine task text.
FINE_DONE = {
    "Move the spike into docs/research/spikes with a README",
    "Commit one run as golden output and verify it reproduces",
    "Plan data and renderer in scripts/plan",
    "Annotate the HTML plan amendment with its time",
    "README and AGENTS truth pass",
    "TODO_LIST: map the status report items to task ids",
    "README, VISION, AGENTS, DOMAIN_LANGUAGE first pass",
    "Directory skeleton: model/, schemas/, cmd/, internal/",
    "Commit the validated seed",
    "SalesOrder decisions including the rejection branch",
    "OrderFulfillmentSaga triggers and compensation",
    "OpenOrders, OrderHistory, SalesBackoffice",
    "StockItem decisions",
    "OrderToCash flow variants",
    "blueprint.yaml: system, groups, contexts, teams, versions",
    "schemas/ layout and file naming",
    "Merge step: model/**/*.gfl to build/erp.gfl",
    "Validate and drift gate wiring",
    "Four mechanical errors: sortedKeys, the second ringColor, two serviceIDs calls; dead sorter, example and messageView out",
    "TODO_LIST.md: every state and every minute from --counts",
}
FINE_WRITTEN = {
    "Universe to gfl event universe exporter",
    "Manifest validation with clear errors",
    "export json step with stable output check",
    "Causal model types: 5 node kinds, 5 edge kinds",
    "GFL JSON front end",
    "Lint R1: kinds, required metadata, MDX safe text",
    "Lint R2: step grammar",
    "Lint R3: every message id resolves, ids unique",
    "Decisions and triggers become produces and triggers edges",
    "Flow scenarios become typed hops",
    "Services and messages",
    "Domains, teams, badges",
    "Data stores and entities",
    "Flows with typed steps, one per variant; ADRs and custom docs (the name after Q14)",
    "Rule: every flow hop is an existing edge",
    "Rule: unreachable commands and orphan events",
    "Rule: saga cycles warning",
}
BLOCKED = {"T29": "Q8", "T27": "Q6, Q4", "T37": "Q10", "T39": "Q9"}

FIRST_CUT = (
    "docs/planning/2026-11-25_19-45-SUPERB-erp-blueprint-pareto-execution-plan.html"
)
SECOND_CUT_PLAN = "docs/planning/2026-11-25_21-22_SUPERB-erp-blueprint-full-plan.md"
PLAN_SLUG = "SUPERB-erp-blueprint-full-plan"

# Tracked files that another session modified while this cut was written. The auto-commit daemon
# committed them as heuristic commits, 8ef2741 and d6b7815.
FOREIGN_CHANGES = [
    "docs/research/spikes/2026-11-25_catalog-v4-model-only/catalog-v4-model-only",
    "docs/research/spikes/2026-11-25_catalog-v4-model-only/golden/eventcatalog/package.json",
]

# How each tier is broken down: (tier, heading, task ids, what it delivers).
BREAKDOWN = [
    (
        1,
        "Green tree",
        ["T32"],
        "the four mechanical errors are fixed. Left: go mod tidy on two modules, golangci-lint "
        "on the package that was repaired, and a buildflow run that stays green.",
    ),
    (
        2,
        "Five documents true",
        ["T38"],
        "TODO_LIST.md, AGENTS.md, README.md, VISION.md and the domain language say what exists, "
        "what the commands are and what is open. A session that reads them starts right.",
    ),
    (
        3,
        "What is left of the foundations",
        ["T01", "T03", "T04", "T05", "T06", "T28"],
        "the flake and CI, the schema helper, the GFL pin and the stable export check, two files "
        "under 300 lines, the executable out of git. T05 is done: it is the example every other "
        "context copies.",
    ),
    (
        3,
        "One way to model",
        ["T02"],
        "the guide: service rules, step grammar, naming, edge ownership, and the meaning of the "
        "model. Every content task depends on it.",
    ),
    (
        3,
        "The pipeline",
        ["T07", "T08"],
        "the catalog build through catalog/v4, a smoke test that runs it, the export of both "
        "trees, erp-graph build, diff and check, and the gates: EventCatalog linter at zero "
        "findings, site build, determinism.",
    ),
    (
        3,
        "Machinery that is trusted",
        ["T33", "T34", "T35", "T36", "T37"],
        "a spec with a failing fixture for every rule, a golden snapshot, CLI contract tests, "
        "coverage measured. Then the two semantic rules in Go, and the thin slice made to pass "
        "them.",
    ),
    (
        4,
        "Pictures and polish, in parallel with the content",
        ["T09", "T10"],
        "five graph views with one palette, and a catalog a newcomer can read.",
    ),
    (
        4,
        "The transaction spine",
        ["T11", "T12", "T13", "T14", "T15", "T16", "T17"],
        "seven context sets, one agent each, on files that do not overlap.",
    ),
    (
        4,
        "The flows that tie it together",
        ["T18", "T26"],
        "Order to Cash end to end and the structural rules proven. Then lifecycle and saga "
        "graphs, the ownership map and the ADR set.",
    ),
    (
        4,
        "Rings 2 and 3",
        ["T19", "T20", "T21", "T22", "T23", "T24"],
        "six context sets in parallel.",
    ),
    (
        4,
        "Closing",
        ["T25", "T27", "T29", "T30", "T31"],
        "schema audit and recalibrated targets, publishing, the browser check, the README from a "
        "clean clone, the upstream drafts.",
    ),
    (
        4,
        "Optional, behind Q9",
        ["T39"],
        "the Lean spike, rebuilt from the report, ending in a verdict.",
    ),
]

# The success criteria of VISION.md: (criterion, state at HEAD, what closes it).
SUCCESS = [
    (
        "`gfl validate` on the merged model exits 0, with the event drift gate",
        "holds on the thin slice",
        "T18 and T25 at full scale",
    ),
    (
        "The profile linter has zero findings",
        "holds on the thin slice",
        "T36, T37, T18 at full scale",
    ),
    (
        "`@eventcatalog/linter` has zero findings at full severity on the plain reference tree",
        "open. Proven once, in the spike",
        "T07, T08",
    ),
    (
        "`npx eventcatalog build` is green with link validation",
        "open. Proven once, in the spike",
        "T08",
    ),
    (
        "Every one of the 39 flows has typed steps and every hop is a declared edge",
        "open. One flow, and one of its variants is not a run of the model",
        "T18, T19 to T24",
    ),
    (
        "Every message has an owner, a summary, a schema and an example",
        "open",
        "T25, with T11 to T24",
    ),
    (
        "Nine graph views render from the model with no manual edits",
        "open. No view exists",
        "T09, T26",
    ),
    (
        "Two builds from one commit are byte identical",
        "open. Proven for the spike, not for the compiler",
        "T08",
    ),
]

# What earlier documents said, where, and what is true: (said, where, true).
ERRATA = [
    (
        "T06 is not started",
        "TODO_LIST.md, 2026-11-26 to 2026-12-11",
        "The compiler core was written on 2026-11-26: 39 rules, green on the thin slice, no "
        "test. Its state is now written.",
    ),
    (
        "T01 lacks dprint.json, cmd/, internal/ and schemas/",
        "TODO_LIST.md, same days",
        "All four exist. What is missing is the flake and CI.",
    ),
    (
        "T05 and T06 come after T02, the guide",
        "Second cut, section 4",
        "Execution did both before the guide, and the guide does not exist. This cut makes T02 "
        "a dependency of every content task.",
    ),
    (
        "Schemas are written in T25, after the contexts",
        "Second cut, T25",
        "The profile change of 2026-11-26 requires the schema and the example of every message "
        "with the model. T25 audits them.",
    ),
    (
        "Tier 1 is the 1 percent",
        "Second cut, section 3",
        "It was 740 of 1954 minutes. This cut prints the share of the hours next to every tier.",
    ),
    (
        "The linter cannot be run at HEAD",
        "Status reports of 2026-12-11, 05:07 (Not verified) and 16:32 (section 4)",
        "Wrong for both. `go build ./...` failed, but `cmd/erp-graph` does not import the broken "
        "package. Built alone it ran all along, and it printed zero findings at 15:47.",
    ),
    (
        "The six errors of internal/catalogbuild are open",
        "This cut, while it was being written",
        "A second session fixed them at 16:16 on 2026-12-11, commits 4bc0cc0 to 66e8df7. The "
        "tree builds, vets and tests again. T32 keeps what is left.",
    ),
    (
        "No LICENSE file",
        "TODO_LIST.md and the plans, until 2026-12-11",
        "A proprietary LICENSE file exists since f7d9741, with template text for CHANGELOG.md "
        "and CONTRIBUTING.md. Nobody chose it. It is Q6.",
    ),
    (
        "The Lean spike is in /tmp",
        "Status report 2026-12-11, section 12",
        "It is gone, and so are the schema helper and the EventCatalog probes. T39 rebuilds "
        "the spike from the report, T03 the helper.",
    ),
    (
        "GFL is pinned by commit 8223aaf",
        "Status report 2026-11-26, item 26",
        "The sibling checkout is at 8e8a5d6, and the binary on PATH is e7172da, dirty. T04 "
        "pins what is current when it runs, and records it.",
    ),
    (
        "catalog by tag v4.15.1",
        "Second cut, risk R5",
        "go.mod pins v4.16.1 since 89f4c1d. The exporter now writes @eventcatalog/core ^5.24.0.",
    ),
    (
        "Q3: recommendation 2.0",
        "Second cut, section 7",
        "AGENTS.md records D6: GFL 1.0 plus the profile now. The plan follows D6.",
    ),
    (
        "31 tasks, 181 fine tasks",
        "AGENTS.md, README.md, VISION.md, TODO_LIST.md",
        "They point at this cut since 2026-12-11.",
    ),
    (
        "The compiler is not built, and schemas are planned",
        "README.md, Status",
        "Both exist. T38 rewrites the section.",
    ),
]

# What this cut decided on its own, so that the owner can overturn it.
CALLS = [
    "Lean is not a leg, and not now. One spike, T39, behind Q9, after T08 and T37.",
    "Content waits for the guide (T02), the gates (T08) and a true thin slice (T37). In the "
    "second cut it waited for the catalog polish, T10.",
    "T04, the GFL toolchain, is machinery. A binary from a dirty commit on PATH is not a "
    "pipeline that anybody else can run.",
    "T09 and T10 run in parallel with the content. They are independent of it, and they are "
    "measured again at full scale in T26.",
    "The history is not rewritten. A red commit in the history costs less than a force push on "
    "two public remotes (Q11).",
    "The red package is fixed forward, not deleted. Its errors are small and known, and the "
    "catalog build is the next machinery task anyway. A second session did fix it at 16:16.",
    "The `addDocs` of that session stays until you say otherwise (Q14). Renaming it again "
    "costs more than the question.",
]

GATES = [
    (
        "V0",
        "Build",
        "`go build ./...`, `go vet ./...` and `go test ./...` exit 0, in the pre-commit run "
        "and in CI",
    ),
    (
        "V1",
        "Model",
        "`gfl validate` on the merged document exits 0, with the event drift gate",
    ),
    ("V2", "Profile", "Profile linter: zero findings"),
    (
        "V3",
        "Structure",
        "Every flow hop is a declared edge. No unreachable command. No orphan event. Declared "
        "edges are symmetric",
    ),
    (
        "V4",
        "Catalog",
        "`@eventcatalog/linter` zero findings including warnings, on the plain reference tree",
    ),
    ["V5", "Site", "`npx eventcatalog build` green, link validation green"],
    (
        "V6",
        "Determinism",
        "Two builds from one commit are byte identical. D2 output is sorted before it is "
        "compared or rendered, because the order of the exporter was not stable at v4.15.1",
    ),
    (
        "V7",
        "Graphs",
        "Every SVG re renders from the model with no manual edits, every view has a legend",
    ),
    (
        "V8",
        "Docs",
        "README, VISION, AGENTS, TODO_LIST and the domain language match what the commands do",
    ),
    (
        "V9",
        "Tests",
        "Every rule has a spec with a fixture that must fail. Coverage of `internal/` is 80 "
        "percent or more, measured",
    ),
    (
        "V10",
        "Meaning",
        "S63 and S64: every variant is a run of the model, and no trigger dispatches an "
        "unhandled command",
    ),
]

RISKS = [
    [
        "R1",
        "GFL 2.0 is ratified with a different shape than the profile assumes",
        "Medium",
        "Medium",
        "The profile mirrors the published 2.0 ontology. Migration is a front end codemod",
    ],
    [
        "R2",
        "The direction gap of the exporter makes the catalog tell the wrong story about sagas",
        "Certain",
        "Medium",
        "A tested pass in this repo (Q13). The upstream draft is T31",
    ],
    [
        "R3",
        "137 services drift in style between parallel agents",
        "High",
        "High",
        "The guide (T02), a spec per rule (T33, T34), the semantic rules (T36), and content "
        "that waits for all three",
    ],
    [
        "R4",
        "Global graphs become unreadable",
        "Medium",
        "High",
        "Global views stop at context level. Detail lives in per context and per flow views. "
        "Measured in T26",
    ],
    [
        "R5",
        "Upstream repos are mid change. GFL has no tag, its checkout moved from 8223aaf to "
        "8e8a5d6 in fifteen days, catalog/v4 is on v4.16.1",
        "High",
        "Low",
        "GFL pinned by commit (T04), catalog by tag v4.16.1",
    ],
    [
        "R6",
        "The tree goes red again. The auto-commit daemon commits every state. The tree was red "
        "for fifteen days and nothing in the repo noticed",
        "High",
        "High",
        "V0 in the pre-commit run and in CI (T01, T32). Tests with every change from T33 on",
    ],
    [
        "R7",
        "GFL 1.0 cannot express guards, quantities or saga state. The three defects of the thin "
        "slice come from that",
        "Certain",
        "Medium",
        "The profile adds a lifecycle table, a reservation entity and a done marker (Q10, T37). "
        "The gap goes into the GFL 2.0 pack (T27)",
    ],
]


def head_sha() -> str:
    try:
        return subprocess.run(
            ["git", "rev-parse", "--short", "HEAD"],
            capture_output=True,
            text=True,
            check=True,
        ).stdout.strip()
    except (OSError, subprocess.CalledProcessError):
        return "unknown"


def services_of(context: str) -> list[tuple[str, str]]:
    for name, _group, _ring, services in CONTEXTS:
        if name == context:
            return services
    raise KeyError(context)


def chunks(items: list, size: int) -> list[list]:
    return [items[start : start + size] for start in range(0, len(items), size)]


def build_fine() -> list[tuple[str, str, int]]:
    fine: list[tuple[str, str, int]] = []
    for (
        task_id,
        _milestone,
        _title,
        _outcome,
        _impact,
        _value,
        _deps,
        contexts,
        flows,
        extra,
    ) in TASKS:
        if contexts or flows:
            for context in contexts:
                todo = [
                    (service, kind)
                    for service, kind in services_of(context)
                    if service not in THIN
                ]
                for chunk in chunks(todo, MAX_FINE_MINUTES // MINUTES_PER_SERVICE):
                    names = ", ".join(service for service, _kind in chunk)
                    fine.append(
                        (
                            task_id,
                            f"Model {context}: {names}",
                            min(MAX_FINE_MINUTES, MINUTES_PER_SERVICE * len(chunk)),
                        )
                    )
            if flows:
                variants = sum(
                    count
                    for flow_id, _title, _group, count in FLOWS
                    if flow_id in flows
                )
                fine.append(
                    (task_id, f"Flows: {', '.join(flows)} ({variants} variants)", 12)
                )
            fine.append((task_id, "Validate, profile lint, catalog diff, review", 12))
        for text, minutes in extra:
            fine.append((task_id, text, minutes))
    return fine


def task_minutes(fine: list[tuple[str, str, int]]) -> dict[str, int]:
    minutes: dict[str, int] = {}
    for task_id, _text, task_min in fine:
        minutes[task_id] = minutes.get(task_id, 0) + task_min
    return minutes


def counts() -> dict:
    services = [
        (context, group, ring, service, kind)
        for context, group, ring, svc in CONTEXTS
        for service, kind in svc
    ]
    return {
        "contexts": len(CONTEXTS),
        "services": len(services),
        "by_kind": {
            kind: sum(1 for entry in services if entry[4] == kind) for kind in KIND
        },
        "commands": sum(OWNED[entry[4]][0] for entry in services),
        "events": sum(OWNED[entry[4]][1] for entry in services),
        "queries": sum(OWNED[entry[4]][2] for entry in services),
        "flows": len(FLOWS),
        "variants": sum(flow[3] for flow in FLOWS),
        "rings": {
            ring: sum(1 for entry in CONTEXTS if entry[2] == ring) for ring in (1, 2, 3)
        },
    }


def priority_order(minutes: dict[str, int]) -> list[tuple]:
    return sorted(
        TASKS,
        key=lambda task: (
            TIER_OF[task[0]],
            -task[4],
            -task[5],
            minutes[task[0]],
            task[0],
        ),
    )


def fine_state(text: str) -> str:
    if text in FINE_DONE:
        return "done"
    if text in FINE_WRITTEN:
        return "written"
    return ""


def progress(task_id: str, fine: list[tuple[str, str, int]]) -> tuple[int, int]:
    """Minutes of a task that are done, and minutes that are written."""
    done = sum(
        count
        for tid, text, count in fine
        if tid == task_id and fine_state(text) == "done"
    )
    written = sum(
        count
        for tid, text, count in fine
        if tid == task_id and fine_state(text) == "written"
    )
    return done, written


def minutes_left(
    minutes: dict[str, int], fine: list[tuple[str, str, int]]
) -> dict[str, int]:
    """Minutes of each task that are neither done nor written."""
    return {
        task_id: total - sum(progress(task_id, fine))
        for task_id, total in minutes.items()
    }


def state_of(
    task_id: str, minutes: dict[str, int], fine: list[tuple[str, str, int]]
) -> str:
    """done, written, partial or not started. A blocked task says so first."""
    done, written = progress(task_id, fine)
    total = minutes[task_id]
    if done == total:
        state = "done"
    elif done + written == total:
        state = "written, untested"
    elif done + written == 0:
        state = "not started"
    else:
        parts = []
        if done:
            parts.append(f"{done} min done")
        if written:
            parts.append(f"{written} min written")
        state = f"partial ({', '.join(parts)} of {total})"
    if task_id in BLOCKED:
        return f"blocked ({BLOCKED[task_id]}), {state}"
    return state


def tier_tasks(tier: int) -> list[tuple]:
    return [task for task in TASKS if TIER_OF[task[0]] == tier]


def hours(minutes: int) -> str:
    return f"{minutes // 60}h {minutes % 60:02d}m"


def share(part: int, whole: int) -> str:
    return f"{round(100 * part / whole)} percent"


def table(headers: list[str], rows: list[list[str]]) -> str:
    lines = [
        "| " + " | ".join(headers) + " |",
        "| " + " | ".join("---" for _header in headers) + " |",
    ]
    lines.extend("| " + " | ".join(row) + " |" for row in rows)
    return "\n".join(lines) + "\n"


def graph_members() -> dict[str, str]:
    """Task id to the graph node that stands for it."""
    return {
        task_id: key for key, _label, members in GRAPH_GROUPS for task_id in members
    }


def graph_order() -> list[str]:
    """Graph nodes in task order. A group stands where its first member stands."""
    member_of = graph_members()
    order: list[str] = []
    for task in TASKS:
        node = member_of.get(task[0], task[0].lower())
        if node not in order:
            order.append(node)
    return order


def graph_labels() -> dict[str, list[str]]:
    member_of = graph_members()
    labels = {
        key: [
            f"{members[0]} to {members[-1]}",
            f"{label}, {len(members)} tasks in parallel",
        ]
        for key, label, members in GRAPH_GROUPS
    }
    labels.update(
        {
            task[0].lower(): [task[0], SHORT[task[0]]]
            for task in TASKS
            if task[0] not in member_of
        }
    )
    return labels


def graph_tiers() -> dict[str, int]:
    member_of = graph_members()
    tiers = {key: TIER_OF[members[0]] for key, _label, members in GRAPH_GROUPS}
    tiers.update(
        {
            task[0].lower(): TIER_OF[task[0]]
            for task in TASKS
            if task[0] not in member_of
        }
    )
    return tiers


def graph_edges() -> list[tuple[str, str, str]]:
    """(from, to, label) for every dependency, collapsed to graph nodes and sorted."""
    member_of = graph_members()
    edges = set()
    for task in TASKS:
        for dependency in task[6]:
            edges.add(
                (
                    member_of.get(dependency, dependency.lower()),
                    member_of.get(task[0], task[0].lower()),
                )
            )
    return [
        (source, target, GRAPH_LABELS.get((source, target), ""))
        for source, target in sorted(edges)
    ]


def tier_name(label: str) -> str:
    return label.split(": ", 1)[1]


def render_mermaid() -> str:
    lines = ["flowchart TB"]
    labels = graph_labels()
    tiers = graph_tiers()
    for tier, label, _result, _outcome in TIERS:
        lines.append(f'  subgraph tier{tier}["Tier {tier}: {tier_name(label)}"]')
        lines.append("    direction LR")
        for node in graph_order():
            if tiers[node] == tier:
                text = "<br/>".join(labels[node])
                lines.append(f'    {node}["{text}"]')
        lines.append("  end")
    for source, target, label in graph_edges():
        arrow = f" -->|{label}| " if label else " --> "
        lines.append(f"  {source}{arrow}{target}")
    return "\n".join(lines)


def render_d2() -> str:
    lines = ["direction: down", ""]
    labels = graph_labels()
    tiers = graph_tiers()
    for tier, label, _result, _outcome in TIERS:
        lines.append(f'tier{tier}: "Tier {tier}: {tier_name(label)}" {{')
        lines.append(f"  grid-columns: {GRID[tier]}")
        for node in graph_order():
            if tiers[node] == tier:
                text = "\\n".join(labels[node])
                lines.append(f'  {node}: "{text}"')
        lines.append("}")
        lines.append("")
    for source, target, label in graph_edges():
        suffix = f': "{label}"' if label else ""
        lines.append(f"{source} -> {target}{suffix}")
    return "\n".join(lines) + "\n"


def verify_states(fine: list[tuple[str, str, int]]) -> None:
    known_decisions = {decision[0] for decision in DECISIONS}
    texts = [text for _task_id, text, _count in fine]
    assert not FINE_DONE & FINE_WRITTEN, "a fine task is done and written"
    for text in FINE_DONE | FINE_WRITTEN:
        assert texts.count(text) == 1, f"state of an unknown fine task: {text}"
    known_tasks = {task[0] for task in TASKS}
    for task_id, decisions in BLOCKED.items():
        assert task_id in known_tasks, task_id
        assert set(decisions.split(", ")) <= known_decisions, task_id


def verify_tiers() -> None:
    known = {task[0] for task in TASKS}
    assert set(TIER_OF) == known, "every task has a tier"
    assert [tier for tier, *_rest in TIERS] == list(range(1, len(TIERS) + 1)), (
        "tiers are numbered from 1"
    )
    assert {TIER_OF[task_id] for task_id in known} == {
        tier for tier, *_rest in TIERS
    }, "every tier has a task"
    assert set(GRID) == {tier for tier, *_rest in TIERS}, "every tier has a grid"


def verify_graph() -> None:
    known = {task[0] for task in TASKS}
    grouped = [task_id for _key, _label, members in GRAPH_GROUPS for task_id in members]
    assert len(grouped) == len(set(grouped)), "a task is in two graph groups"
    assert set(grouped) <= known, "a graph group names an unknown task"
    edges = {(source, target) for source, target, _label in graph_edges()}
    for edge in GRAPH_LABELS:
        assert edge in edges, (
            f"a graph label sits on an edge that does not exist: {edge}"
        )


def verify_routing() -> None:
    assert {source for source, _numbers, _lives_in, _state in ROUTING} <= set(REPORTS), (
        "a routing row names a report that is not in REPORTS"
    )
    for report, (_path, items, _section, _note) in REPORTS.items():
        routed = [
            item
            for source, numbers, *_rest in ROUTING
            if source == report
            for item in numbers
        ]
        assert sorted(routed) == list(range(1, items + 1)), f"routing of {report}"
    targets = (
        {task[0] for task in TASKS}
        | {decision[0] for decision in DECISIONS}
        | {"ROADMAP", "none"}
    )
    for _source, _numbers, lives_in, _state in ROUTING:
        assert set(lives_in.split(", ")) <= targets, lives_in


def verify_breakdown() -> None:
    listed = [
        task_id for _tier, _heading, task_ids, _why in BREAKDOWN for task_id in task_ids
    ]
    assert sorted(listed) == sorted(task[0] for task in TASKS), (
        "the Pareto breakdown lists every task once"
    )
    for tier, _heading, task_ids, _why in BREAKDOWN:
        assert all(TIER_OF[task_id] == tier for task_id in task_ids), task_ids


def verify(fine: list[tuple[str, str, int]], minutes: dict[str, int]) -> None:
    assert len({task[0] for task in TASKS}) == len(TASKS), "task ids must be unique"
    assert len({context for context, *_ in CONTEXTS}) == len(CONTEXTS), (
        "context names must be unique"
    )
    services = [
        service for _context, _group, _ring, svc in CONTEXTS for service, _kind in svc
    ]
    assert len(set(services)) == len(services), "service names must be unique"
    assert all(0 < count <= MAX_FINE_MINUTES for _tid, _text, count in fine), (
        "fine task over the limit or without minutes"
    )
    assert all(30 <= total <= 100 for total in minutes.values()), minutes
    covered = set(THIN) | {
        service
        for task_id, text, _count in fine
        if task_id != "T05" and text.startswith("Model ")
        for service in text.split(": ", 1)[1].split(", ")
    }
    assert covered == set(services), sorted(set(services) ^ covered)
    known = {task[0] for task in TASKS}
    for task in TASKS:
        assert set(task[6]) <= known, task[0]
    verify_states(fine)
    verify_tiers()
    verify_graph()
    verify_routing()
    verify_breakdown()


def render_why(fine: list[tuple[str, str, int]], minutes: dict[str, int]) -> str:
    cut_tasks, cut_fine, cut_minutes, _tier_one = SECOND_CUT
    parts: list[str] = []
    parts.append("## 1. Why there is a third cut\n")
    parts.append(
        "Three status reports, one on 2026-11-26 and two on 2026-12-11, found the same thing "
        "about the second cut. Its order was right and it was not followed: the model and the "
        "compiler came before the guide, and the compiler was committed half written. The tree "
        "did not build for fifteen days, until the session behind the third report fixed it "
        f"at {AT_HEAD['green_again']}, while this cut was being written. The states of the "
        "second cut went stale on the day the compiler was written. This cut keeps every task "
        "that is still right, changes the order where the order was the problem, and makes the "
        "order a dependency.\n"
    )
    parts.append(
        table(
            ["Topic", "Second cut, 2026-11-25", "Third cut"],
            [
                [
                    "Tree",
                    f"Assumed green. It was red from {AT_HEAD['red_since']} to "
                    f"{AT_HEAD['green_again']}: `go build ./...` failed on six errors",
                    "T32 keeps it green: go mod tidy, golangci-lint, the buildflow run. No "
                    "other task starts before it",
                ],
                [
                    "Order",
                    "Guide, thin slice, pipeline, content. Execution modeled first, and the "
                    "guide was never written",
                    "Dependencies enforce it. Content, T11 to T17, starts after the guide (T02), "
                    "the gates (T08) and a true thin slice (T37)",
                ],
                [
                    "Tests",
                    "None planned for a rule",
                    "T33 to T35: a spec with a failing fixture for every rule, a golden "
                    "snapshot, CLI tests, coverage measured",
                ],
                [
                    "Meaning",
                    "Shape checks. Each rule looks at one hop or one branch",
                    "T36 adds the two checks of the Lean spike, in Go: a variant is a run of "
                    "the model (S63), and every trigger-dispatched command is handled in every "
                    "reachable state (S64). T37 makes the thin slice pass",
                ],
                [
                    "Schemas",
                    "Written in T25, after the contexts",
                    "Written with each context, as the profile says since 2026-11-26. T25 "
                    "audits them and recalibrates the targets",
                ],
                [
                    "Documents",
                    "True on 2026-11-25",
                    "T38 makes the five documents true. The State column of this plan comes "
                    "from the code, not from memory",
                ],
                [
                    "Lean",
                    "Not in the plan",
                    "Not a leg, and not now. One gated spike, T39, behind Q9",
                ],
                [
                    "Decisions for the owner",
                    "8",
                    f"{len(DECISIONS)}: the Lean leg, silence, the history, generated files, "
                    "the direction fix",
                ],
                [
                    "Tasks",
                    str(cut_tasks),
                    f"{len(TASKS)}. T32 to T39 come from the two reports",
                ],
                [
                    "Effort",
                    f"{cut_fine} fine tasks, {hours(cut_minutes)}",
                    f"{len(fine)} fine tasks, {hours(sum(minutes.values()))}",
                ],
            ],
        )
    )
    return "\n".join(parts)


def render_where_it_stands(
    minutes: dict[str, int], fine: list[tuple[str, str, int]]
) -> str:
    totals = counts()
    parts: list[str] = []
    messages_at_head = AT_HEAD["commands"] + AT_HEAD["events"] + AT_HEAD["queries"]
    messages_target = totals["commands"] + totals["events"] + totals["queries"]
    without_tests = AT_HEAD["packages"] - AT_HEAD["packages_with_tests"]
    states = {task[0]: state_of(task[0], minutes, fine) for task in TASKS}

    def states_with(*tokens: str) -> list[str]:
        return [
            state
            for state in states.values()
            if all(token in state for token in tokens)
        ]

    done = sum(1 for state in states.values() if state == "done")
    written = sum(1 for state in states.values() if state == "written, untested")
    blocked = states_with("blocked")
    partial = [state for state in states_with("partial") if "blocked" not in state]
    not_started = [
        state for state in states_with("not started") if "blocked" not in state
    ]

    parts.append("## 2. Where it stands\n")
    parts.append(
        table(
            ["State", "Tasks", "Meaning"],
            [
                ["done", str(done), "Finished and verified by a command"],
                [
                    "written, untested",
                    str(written),
                    "Every fine task exists and works on the thin slice. Nothing tests it",
                ],
                [
                    "partial",
                    str(len(partial)),
                    "Some fine tasks are done or written. Section 5 says which",
                ],
                [
                    "blocked",
                    str(len(blocked)),
                    "Needs an owner decision before anyone can start: "
                    + ", ".join(sorted(BLOCKED)),
                ],
                [
                    "not started",
                    str(len(not_started)),
                    "Planned, nothing written",
                ],
            ],
        )
    )
    parts.append(
        f"Verified by command for this cut on {AT_HEAD['date']} at `{AT_HEAD['sha']}`:\n"
    )
    parts.append(
        table(
            ["Fact", "Command and result"],
            [
                [
                    "Go build, whole module",
                    f"`go build ./...` exits 0. The six errors in `internal/catalogbuild` were "
                    f"fixed on {AT_HEAD['green_again']}",
                ],
                [
                    "Go build, the CLI",
                    "`go build -o /tmp/erp-graph-check ./cmd/erp-graph` exits 0. The CLI has two "
                    "commands, `lint` and `rules`. Nothing calls the catalog builder yet",
                ],
                [
                    "Profile linter",
                    f"`erp-graph-check lint` exits 0 with zero findings. {AT_HEAD['services']} "
                    f"services, {AT_HEAD['commands']} commands, {AT_HEAD['events']} events, "
                    f"{AT_HEAD['queries']} queries, {AT_HEAD['flows']} flow with "
                    f"{AT_HEAD['variants']} variants, {AT_HEAD['edges']} edges",
                ],
                [
                    "GFL validate",
                    f"run by `lint`: valid, {AT_HEAD['features']} features, "
                    f"{AT_HEAD['scenarios']} scenarios, no drift against the event universe of "
                    f"{AT_HEAD['events']} events",
                ],
                ["Go vet", "`go vet ./...`: no output"],
                [
                    "Go tests",
                    f"`go test ./...` exits 0. {AT_HEAD['packages_with_tests']} package has "
                    f"tests and passes (`internal/naming`), {without_tests} have no test file",
                ],
                [
                    "Rule table",
                    f"`erp-graph rules` lists {AT_HEAD['rules']} rules. "
                    f"{AT_HEAD['rules_missing_from_the_table']} rules the linter applies are "
                    "missing from it: C70 to C76 and G00",
                ],
                [
                    "Repo",
                    "no `flake.nix`. `.github/` holds `dependabot.yml` only. `LICENSE` is "
                    "proprietary since f7d9741, and `CHANGELOG.md` and `CONTRIBUTING.md` are "
                    "template text (Q6)",
                ],
                [
                    "Evidence",
                    "`/tmp/erp-lean-spike`, `/tmp/erp-tools` and `/tmp/ec-*` do not exist any "
                    "more. The findings survive in `docs/status/2026-12-11_05-07_*.md`, "
                    "sections 2 and 12",
                ],
            ],
        )
    )
    parts.append("The thin slice against the targets of VISION.md:\n")
    measures = [
        ("Services", AT_HEAD["services"], totals["services"]),
        ("Commands", AT_HEAD["commands"], totals["commands"]),
        ("Events", AT_HEAD["events"], totals["events"]),
        ("Queries", AT_HEAD["queries"], totals["queries"]),
        ("Messages", messages_at_head, messages_target),
        ("Flows", AT_HEAD["flows"], totals["flows"]),
        (
            "Packages with a test",
            AT_HEAD["packages_with_tests"],
            AT_HEAD["packages"],
        ),
    ]
    parts.append(
        table(
            ["Measure", "At HEAD", "Target", "Share"],
            [
                [name, str(now), str(target), share(now, target)]
                for name, now, target in measures
            ],
        )
    )
    holds = sum(
        1 for _criterion, state, _closes in SUCCESS if state.startswith("holds")
    )
    parts.append(
        f"The success criteria of VISION.md. {holds} of {len(SUCCESS)} hold, both on the thin "
        "slice:\n"
    )
    parts.append(
        table(
            ["#", "Criterion", "At HEAD", "Closed by"],
            [
                [str(number), criterion, state, closes]
                for number, (criterion, state, closes) in enumerate(SUCCESS, start=1)
            ],
        )
    )
    parts.append(
        "Quoted, not verified: the Lean spike of 2026-12-11 counted "
        f"{LEAN_SPIKE['states']} reachable states on the thin slice and {LEAN_SPIKE['entries']} "
        f"entries in which a command reaches a state. By command and state they are "
        f"{LEAN_SPIKE['gaps']} gaps, {LEAN_SPIKE['trigger_gaps']} with a trigger as dispatcher "
        f"and {LEAN_SPIKE['gateway_gaps']} from a gateway. The spike is lost, so these numbers "
        "were not recomputed.\n"
    )
    dirty = "\n".join(f"- `{path}`" for path in FOREIGN_CHANGES)
    parts.append(
        "A second session worked in this checkout while the cut was written. It fixed the six "
        "compile errors, and the auto-commit daemon committed its files and the two below, "
        "modified at 07:07, as heuristic commits (8ef2741, d6b7815):\n\n" + dirty + "\n"
    )
    parts.append(
        "This cut touched neither of them. T28 takes the executable out of git, which ends this "
        "kind of dirt.\n"
    )
    parts.append(
        "Not verified in this cut: `go mod tidy` on the two modules the buildflow preflight "
        "flags, `golangci-lint`, a full `buildflow` run, and `nix build`, for which there is no "
        "flake. The catalog builder has never been run by anyone: nothing calls it. That is T32 "
        "and T07.\n"
    )
    return "\n".join(parts)


def render_pareto(minutes: dict[str, int], fine: list[tuple[str, str, int]]) -> str:
    total_minutes = sum(minutes.values())
    left = minutes_left(minutes, fine)
    total_left = sum(left.values())
    parts: list[str] = []
    parts.append("## 3. Pareto breakdown\n")
    parts.append(
        "The result is the eight success criteria of VISION.md. The Pareto shares are the frame "
        "for the order. Effort is what a tier costs, Left is what is neither done nor written, "
        "both in fine task minutes. They stand next to the shares so that nobody reads 1 percent "
        "as a promise.\n"
    )
    rows = []
    for tier, label, result, outcome in TIERS:
        tasks = tier_tasks(tier)
        tier_minutes = sum(minutes[task[0]] for task in tasks)
        tier_left = sum(left[task[0]] for task in tasks)
        tier_fine = sum(1 for entry in fine if TIER_OF[entry[0]] == tier)
        rows.append(
            [
                str(tier),
                label,
                result,
                ", ".join(task[0] for task in tasks),
                str(len(tasks)),
                str(tier_fine),
                hours(tier_minutes),
                hours(tier_left),
                share(tier_left, total_left),
                outcome,
            ]
        )
    parts.append(
        table(
            [
                "Tier",
                "Work",
                "Result",
                "Tasks",
                "#",
                "Fine",
                "Effort",
                "Left",
                "Share of the hours left",
                "Outcome",
            ],
            rows,
        )
    )
    cut_tasks, cut_fine, cut_minutes, cut_tier_one = SECOND_CUT
    first_left = sum(left[task[0]] for tier in (1, 2) for task in tier_tasks(tier))
    third_left = sum(left[task[0]] for task in tier_tasks(3))
    parts.append(
        f"Total: {len(TASKS)} tasks, {len(fine)} fine tasks, {hours(total_minutes)}, of which "
        f"{hours(total_left)} are left. The second cut had {cut_tasks} tasks and {cut_fine} fine "
        f"tasks in {hours(cut_minutes)}, and it called {hours(cut_tier_one)} of them its 1 percent.\n"
    )
    parts.append(
        "What is true behind the frame: tiers 1 and 2 together are "
        f"{share(first_left, total_left)} of the hours left, and tier 3 is "
        f"{share(third_left, total_left)}, not 20. The machinery was built without tests and left "
        "red, and this is what it costs to make it trustworthy. After tier 3, five of the eight "
        "success criteria hold, each on the thin slice (validate, profile linter, catalog linter, "
        "site build, determinism). The other three are content. A task of tier 4 that starts "
        "before its tier 3 dependencies are done is the mistake of the last fifteen days, when "
        "content was modeled before the guide existed and nothing could be built.\n"
    )
    parts.append("### Each tier broken down\n")
    for tier, label, _result, _outcome in TIERS:
        tier_left = sum(left[task[0]] for task in tier_tasks(tier))
        parts.append(
            f"#### Tier {tier}, {label}: {len(tier_tasks(tier))} tasks, {hours(tier_left)} left\n"
        )
        for breakdown_tier, heading, task_ids, why in BREAKDOWN:
            if breakdown_tier != tier:
                continue
            group_left = sum(left[task_id] for task_id in task_ids)
            group_minutes = sum(minutes[task_id] for task_id in task_ids)
            parts.append(
                f"- **{heading}**, {', '.join(task_ids)}, {hours(group_left)} left of "
                f"{hours(group_minutes)}: {why}"
            )
        parts.append("")
    return "\n".join(parts)


def render_comprehensive_plan(
    minutes: dict[str, int], fine: list[tuple[str, str, int]]
) -> str:
    order = priority_order(minutes)
    rank = {task[0]: number for number, task in enumerate(order, start=1)}
    parts: list[str] = []
    parts.append("## 4. Comprehensive plan\n")
    parts.append(
        f"All {len(TASKS)} TODOs as tasks of 30 to 100 minutes, sorted by tier, then impact, "
        "then customer value, then effort. Impact is 1 (nice) to 5 (decisive) for the success of "
        "the plan. Customer value is what a reader of the graphs and the catalog gains, 1 to 5. "
        "State: done means verified by a command. Written means the code exists and works on the "
        "thin slice, without a test.\n"
    )
    rows = []
    for task in order:
        (
            task_id,
            milestone,
            _title,
            outcome,
            impact,
            value,
            deps,
            _contexts,
            _flows,
            _extra,
        ) = task
        rows.append(
            [
                str(rank[task_id]),
                f"**{task_id}** {SHORT[task_id]}",
                milestone,
                outcome,
                state_of(task_id, minutes, fine),
                f"Tier {TIER_OF[task_id]}",
                str(impact),
                str(value),
                str(minutes[task_id]),
                ", ".join(deps) or "-",
            ]
        )
    parts.append(
        table(
            [
                "Rank",
                "Task",
                "Stage",
                "Outcome",
                "State",
                "Tier",
                "Impact",
                "Value",
                "Min",
                "After",
            ],
            rows,
        )
    )
    return "\n".join(parts)


def render_fine(minutes: dict[str, int], fine: list[tuple[str, str, int]]) -> str:
    totals = counts()
    order = priority_order(minutes)
    parts: list[str] = []
    parts.append("## 5. Fine breakdown\n")
    parts.append(
        f"Every task broken into fine tasks of {MAX_FINE_MINUTES} minutes at most, in the order "
        f"of section 4. The modeling rows are the service inventory: every one of the "
        f"{totals['services'] - len(THIN)} services outside the thin slice is modeled in exactly "
        f"one fine task. The {len(THIN)} services of the thin slice are T05, and T37 makes them "
        "true.\n"
    )
    rows = []
    for number, (task_id, text, task_min) in enumerate(
        [entry for task in order for entry in fine if entry[0] == task[0]],
        start=1,
    ):
        rows.append([f"F{number:03d}", text, str(task_min), task_id, fine_state(text)])
    parts.append(table(["Fine", "Task", "Min", "For", "State"], rows))
    return "\n".join(parts)


def render_graph_section(stamp: str) -> str:
    parts: list[str] = []
    parts.append("## 6. Execution graph\n")
    parts.append(
        "Every edge is a dependency of section 4 and nothing else: the renderer derives the "
        "graph from the task data. T11 to T17 are one node because they are independent and run "
        "in parallel, one agent per task. T19 to T24 likewise. The spine of the graph is the "
        "chain T32, T33 to T37. It is what gives the model a meaning before 25 more contexts "
        "are written in it.\n"
    )
    parts.append("### Mermaid\n")
    parts.append("```mermaid\n" + render_mermaid() + "\n```\n")
    parts.append("### D2\n")
    parts.append(
        f"Source of the rendered diagram: "
        f"`docs/architecture-understanding/{stamp}_{PLAN_SLUG}-execution-graph.d2`, rendered "
        "with `d2 --layout=elk --pad 40`.\n"
    )
    parts.append("```d2\n" + render_d2() + "```\n")
    return "\n".join(parts)


def render_decisions() -> str:
    parts: list[str] = []
    parts.append("## 7. Decisions only you can make\n")
    parts.append(
        "These are tracked here so they are not lost. Nothing in section 4 waits for them except "
        "where Unblocks says so. Q10 has the longest tail: every fine task of T37, and the "
        "meaning of every lifecycle, wait for it.\n"
    )
    parts.append(
        table(
            ["ID", "Question", "Recommendation", "Unblocks", "What was tried"],
            [list(row) for row in DECISIONS],
        )
    )
    return "\n".join(parts)


def render_gates() -> str:
    parts: list[str] = []
    parts.append("## 8. Gates\n")
    parts.append("A gate is a check that must pass before a change counts as done.\n")
    parts.append(table(["#", "Gate", "Passes when"], [list(row) for row in GATES]))
    return "\n".join(parts)


def render_risks() -> str:
    parts: list[str] = []
    parts.append("## 9. Risks\n")
    parts.append(
        table(
            ["#", "Risk", "Likelihood", "Impact", "Mitigation"],
            [list(row) for row in RISKS],
        )
    )
    return "\n".join(parts)


def render_assumptions() -> str:
    totals = counts()
    parts: list[str] = []
    parts.append("## 10. Assumptions and open gaps\n")
    parts.append(
        "\n".join(
            [
                "- Service, message and flow counts are targets from fixed per kind assumptions, "
                "not measurements. Recalibrated in T25.",
                f"- The thin slice has {AT_HEAD['services']} services. Nothing above "
                f"{share(AT_HEAD['services'], totals['services'])} of the services has ever been "
                "compiled.",
                "- Four minutes per service is the estimate of the second cut, calibrated on "
                "nothing. The thin slice took a session. Read the hours of tier 4 as a lower "
                "bound.",
                "- Effort is the sum of fine task estimates for agent execution. Human review "
                "time is not included.",
                f"- Targets: {totals['commands']} commands, {totals['events']} events, "
                f"{totals['queries']} queries for {totals['services']} services in "
                f"{totals['contexts']} contexts.",
                "- The catalog spike proves the pipeline on 6 services. It does not test scale, "
                "nested domains, ADR export or the hub merge.",
                "- The unstable edge order of the D2 exporter is a verified defect at v4.15.1. "
                "Until it is fixed upstream, or disproved at v4.16.1, this repo sorts D2 output "
                "itself.",
                "- The numbers of the Lean spike are quoted from its status report. The spike is "
                "lost and none of them was recomputed.",
                "- This plan has more tasks and more fine tasks than the pareto-planning skill "
                "asks for, 27 and 150, because every TODO is included.",
            ]
        )
        + "\n"
    )
    return "\n".join(parts)


def render_errata_and_routing() -> str:
    items_total = sum(items for _path, items, _section, _note in REPORTS.values())
    parts: list[str] = []
    parts.append("## 11. Errata and routing\n")
    parts.append(
        "A plan written without reading the last one dispatches work that is already done. The "
        f"{len(REPORTS)} status reports list {items_total} next items. Each one has exactly one "
        "home below, and the renderer asserts that none is missing and none is counted twice.\n"
    )
    parts.append("### 11.1 Corrections to earlier documents\n")
    parts.append(
        table(["What was said", "Where", "What is true"], [list(row) for row in ERRATA])
    )
    parts.append("### 11.2 Calls this cut makes\n")
    parts.append(
        "Each call can be overturned. Overturning one changes the plan, not the code.\n"
    )
    parts.extend(f"{number}. {call}" for number, call in enumerate(CALLS, start=1))
    parts.append("")
    number = 3
    for report, (path, items, section, note) in REPORTS.items():
        parts.append(
            f"### 11.{number} Next list of the status report of {report}, {items} items\n"
        )
        parts.append(f"Source: `{path}`, section {section}.\n")
        if note:
            parts.append(note + "\n")
        rows = []
        for source, numbers, lives_in, state in ROUTING:
            if source != report:
                continue
            item = str(numbers[0])
            if len(numbers) > 1:
                item = f"{numbers[0]} to {numbers[-1]}"
            rows.append([item, lives_in, state])
        parts.append(table(["Item", "Lives in", "State"], rows))
        number += 1
    parts.append(f"### 11.{number} Ideas of ROADMAP.md\n")
    parts.append(
        "The roadmap says of itself that its items are not actionable tasks. They stay there "
        "unless a task below picks one up.\n"
    )
    parts.append(
        table(["Idea", "Lives in", "State"], [list(row) for row in ROADMAP_ROUTING])
    )
    return "\n".join(parts)


def render_markdown(
    stamp: str, fine: list[tuple[str, str, int]], minutes: dict[str, int]
) -> str:
    parts: list[str] = []
    add = parts.append
    add("# ERP blueprint: full plan, third cut\n")
    add(
        f"Written {stamp.replace('_', ' ')} CET at HEAD `{head_sha()}`, the commit before this "
        f"plan. Supersedes `{SECOND_CUT_PLAN}`, the second cut of 2026-11-25, which superseded the "
        f"task lists of the first cut, `{FIRST_CUT}`. Neither older file is changed: the first "
        "cut stays the design and evidence record, the second cut stays the record of what was "
        "planned and in which order.\n"
    )
    add(
        "Every count here is computed by `python3 scripts/plan/render_plan.py --counts` from "
        f"`scripts/plan/plan_data.py`. Every state is that of {AT_HEAD['date'][:10]}, verified "
        f"by command at `{AT_HEAD['sha']}`.\n"
    )
    add(
        "**How to read it.** Section 3 is the short answer: four tiers, in the order to do "
        "them. Section 4 has every task, section 5 every fine task, section 6 the graph. Section "
        "7 is what only the owner can decide. Section 11 says where every item of the two status "
        "reports went.\n"
    )
    add(render_why(fine, minutes))
    add(render_where_it_stands(minutes, fine))
    add(render_pareto(minutes, fine))
    add(render_comprehensive_plan(minutes, fine))
    add(render_fine(minutes, fine))
    add(render_graph_section(stamp))
    add(render_decisions())
    add(render_gates())
    add(render_risks())
    add(render_assumptions())
    add(render_errata_and_routing())
    return "\n".join(parts)


MINUTE_PATTERN = re.compile(r"_~(\d+) min_")


def check_todo(repo: Path, minutes: dict[str, int]) -> list[str]:
    """Return what TODO_LIST.md gets wrong: missing ids and minutes that differ."""
    path = repo / "TODO_LIST.md"
    if not path.exists():
        return ["TODO_LIST.md is missing"]
    text = path.read_text(encoding="utf-8")
    wrong = [
        f"{task[0]} ({minutes[task[0]]} min)"
        for task in TASKS
        if f"**{task[0]} " not in text
    ]
    for task in TASKS:
        line = next((row for row in text.splitlines() if f"**{task[0]} " in row), "")
        found = MINUTE_PATTERN.search(line)
        if found and int(found.group(1)) != minutes[task[0]]:
            wrong.append(
                f"{task[0]}: TODO_LIST.md says {found.group(1)} min, the plan has "
                f"{minutes[task[0]]}"
            )
    wrong.extend(
        f"{decision[0]} ({decision[1]})"
        for decision in DECISIONS
        if f"**{decision[0]}" not in text
    )
    return wrong


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--counts", action="store_true", help="print the computed numbers"
    )
    parser.add_argument(
        "--check-todo",
        action="store_true",
        help="verify TODO_LIST.md carries every task and decision id, and the right minutes",
    )
    parser.add_argument(
        "stamp", nargs="?", help="YYYY-MM-DD_HH-MM. Writes the plan and the D2 source"
    )
    arguments = parser.parse_args()

    fine = build_fine()
    minutes = task_minutes(fine)
    verify(fine, minutes)
    totals = counts()
    total_minutes = sum(minutes.values())
    left = minutes_left(minutes, fine)
    total_left = sum(left.values())
    repo = Path(__file__).resolve().parents[2]

    if arguments.check_todo:
        wrong = check_todo(repo, minutes)
        print(
            "TODO_LIST.md carries every task and decision id, with the minutes of the plan"
            if not wrong
            else "wrong in TODO_LIST.md:\n" + "\n".join(wrong)
        )
        return 1 if wrong else 0

    if arguments.counts or not arguments.stamp:
        summary = dict(
            totals,
            tasks=len(TASKS),
            fine=len(fine),
            minutes=total_minutes,
            left=total_left,
        )
        print(" ".join(f"{key}={value}" for key, value in sorted(summary.items())))
        for task in TASKS:
            print(
                f"{task[0]} {minutes[task[0]]:>3} min  {state_of(task[0], minutes, fine)}"
            )
        for tier, label, _result, _outcome in TIERS:
            tier_minutes = sum(minutes[task[0]] for task in tier_tasks(tier))
            tier_left = sum(left[task[0]] for task in tier_tasks(tier))
            print(
                f"tier {tier} {label}: tasks={len(tier_tasks(tier))} "
                f"minutes={tier_minutes} left={tier_left} "
                f"share_of_hours_left={share(tier_left, total_left)}"
            )
        return 0

    plan = repo / "docs" / "planning" / f"{arguments.stamp}_{PLAN_SLUG}.md"
    diagram = (
        repo
        / "docs"
        / "architecture-understanding"
        / f"{arguments.stamp}_{PLAN_SLUG}-execution-graph.d2"
    )
    plan.write_text(render_markdown(arguments.stamp, fine, minutes), encoding="utf-8")
    diagram.write_text(render_d2(), encoding="utf-8")
    print(f"wrote {plan.relative_to(repo)} and {diagram.relative_to(repo)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
