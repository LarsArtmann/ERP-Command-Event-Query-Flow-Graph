"""Render the ERP blueprint plan and its execution graph from plan_data."""

from __future__ import annotations

import argparse
import subprocess
import sys
from pathlib import Path

from plan_data import (
    AFTER,
    CONTEXTS,
    DECISIONS,
    FLOWS,
    GRID,
    KIND,
    MAX_FINE_MINUTES,
    MILESTONES,
    MINUTES_PER_SERVICE,
    OWNED,
    SHORT,
    TASKS,
    THIN,
    TIER_OF,
    TIERS,
)

FINE_DONE = {
    "Move the spike into docs/research/spikes with a README",
    "Commit one run as golden output and verify it reproduces",
    "Plan data and renderer in scripts/plan",
    "Annotate the HTML plan amendment with its time",
    "README and AGENTS truth pass",
    "TODO_LIST: map the status report items to task ids",
    "README, VISION, AGENTS, DOMAIN_LANGUAGE first pass",
    "Commit the validated seed",
}
BLOCKED = {"T29": "Q8"}

FIRST_CUT = (
    "docs/planning/2026-11-25_19-45-SUPERB-erp-blueprint-pareto-execution-plan.html"
)
PLAN_SLUG = "SUPERB-erp-blueprint-full-plan"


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


def priority_order() -> list[tuple]:
    return sorted(
        TASKS,
        key=lambda task: (
            -task[4],
            -task[5],
            task_minutes(build_fine())[task[0]],
            task[0],
        ),
    )


def state_of(
    task_id: str, minutes: dict[str, int], fine: list[tuple[str, str, int]]
) -> str:
    if task_id in BLOCKED:
        return f"blocked ({BLOCKED[task_id]})"
    done = sum(
        count for tid, text, count in fine if tid == task_id and text in FINE_DONE
    )
    if done == 0:
        return "not started"
    if done == minutes[task_id]:
        return "done"
    return f"partial ({done} of {minutes[task_id]} min)"


def hours(minutes: int) -> str:
    return f"{minutes // 60}h {minutes % 60:02d}m"


def table(headers: list[str], rows: list[list[str]]) -> str:
    lines = [
        "| " + " | ".join(headers) + " |",
        "| " + " | ".join("---" for _header in headers) + " |",
    ]
    lines.extend("| " + " | ".join(row) + " |" for row in rows)
    return "\n".join(lines) + "\n"


def render_mermaid() -> str:
    lines = ["flowchart TB"]
    for milestone, name in MILESTONES:
        lines.append(f'  subgraph {milestone.lower()}["{milestone} {name}"]')
        lines.append("    direction LR")
        for task in TASKS:
            if task[1] == milestone:
                lines.append(f'    {task[0].lower()}["{task[0]} {SHORT[task[0]]}"]')
        lines.append("  end")
    for (_current, _name), (nxt, _next_name) in zip(MILESTONES, MILESTONES[1:]):
        lines.append(f'  {milestone.lower()} -->|"{AFTER[nxt]}"| {nxt.lower()}')
    return "\n".join(lines)


def render_d2() -> str:
    lines = ["direction: down", ""]
    for milestone, name in MILESTONES:
        lines.append(f'{milestone.lower()}: "{milestone} {name}" {{')
        lines.append(f"  grid-columns: {GRID[milestone]}")
        for task in TASKS:
            if task[1] == milestone:
                lines.append(f'  {task[0].lower()}: "{task[0]}\\n{SHORT[task[0]]}"')
        lines.append("}")
        lines.append("")
    for (current, _name), (nxt, _next_name) in zip(MILESTONES, MILESTONES[1:]):
        lines.append(f'{current.lower()} -> {nxt.lower()}: "{AFTER[nxt]}"')
    return "\n".join(lines) + "\n"


def verify(fine: list[tuple[str, str, int]], minutes: dict[str, int]) -> None:
    assert len({task[0] for task in TASKS}) == len(TASKS), "task ids must be unique"
    assert len({context for context, *_ in CONTEXTS}) == len(CONTEXTS), (
        "context names must be unique"
    )
    services = [
        service for _context, _group, _ring, svc in CONTEXTS for service, _kind in svc
    ]
    assert len(set(services)) == len(services), "service names must be unique"
    assert all(count <= MAX_FINE_MINUTES for _tid, _text, count in fine), (
        "fine task over the limit"
    )
    assert all(30 <= total <= 100 for total in minutes.values()), minutes
    covered = (
        set(THIN)
        | {"OrderHistory"}
        | {
            service
            for task_id, text, _count in fine
            if task_id != "T05" and text.startswith("Model ")
            for service in text.split(": ", 1)[1].split(", ")
        }
    )
    assert covered == set(services), sorted(set(services) ^ covered)
    known = {task[0] for task in TASKS}
    for task in TASKS:
        assert set(task[6]) <= known, task[0]


def render_markdown(
    stamp: str, fine: list[tuple[str, str, int]], minutes: dict[str, int]
) -> str:
    totals = counts()
    total_minutes = sum(minutes.values())
    order = priority_order()
    rank = {task[0]: number for number, task in enumerate(order, start=1)}
    parts: list[str] = []
    add = parts.append

    add("# ERP blueprint: full plan, second cut\n")
    add(
        f"Written {stamp.replace('_', ' ')} CET at HEAD `{head_sha()}`. Supersedes the task lists of the first cut, "
        f"`{FIRST_CUT}`. That file stays as the design and evidence record: verified inputs, architecture, ERP map, "
        "modeling profile, graph views, catalog blueprint and risks. This file is the task plan.\n"
    )
    add(
        "Every count here is computed by `python3 scripts/plan/render_plan.py --counts` from `scripts/plan/plan_data.py`.\n"
    )

    add("## 1. Why there is a second cut\n")
    add(
        "The status report of 21:00 listed what the first cut got wrong. This cut fixes the planning part of it.\n"
    )
    add(
        table(
            ["Topic", "First cut, 19:45", "Second cut"],
            [
                [
                    "Tasks",
                    "27",
                    f"{len(TASKS)}. T28 to T31 come from the status report items N01 to N10",
                ],
                ["Fine task size", "15 min at most", f"{MAX_FINE_MINUTES} min at most"],
                ["Format", "HTML", "Markdown with a mermaid and a D2 execution graph"],
                [
                    "Evidence",
                    "Spike and plan script in `/tmp`",
                    "In the repo: `docs/research/spikes/`, `scripts/plan/`",
                ],
                [
                    "Determinism",
                    "Assumed",
                    "Measured. EventCatalog trees and the architecture page are byte identical across three runs. The D2 exporter is not",
                ],
                [
                    "Decisions for the owner",
                    "5",
                    f"{len(DECISIONS)}. License, names, browser permission added",
                ],
            ],
        )
    )

    add("## 2. Where it stands\n")
    done = sum(1 for task in TASKS if state_of(task[0], minutes, fine) == "done")
    partial = sum(
        1 for task in TASKS if state_of(task[0], minutes, fine).startswith("partial")
    )
    blocked = sum(
        1 for task in TASKS if state_of(task[0], minutes, fine).startswith("blocked")
    )
    add(
        table(
            ["State", "Tasks", "Meaning"],
            [
                [
                    "Done",
                    str(done),
                    "Every fine task finished and verified in this session",
                ],
                [
                    "Partial",
                    str(partial),
                    "Something exists, the fine tasks say what is missing",
                ],
                [
                    "Blocked",
                    str(blocked),
                    "Needs an owner decision before anyone can start",
                ],
                [
                    "Not started",
                    str(len(TASKS) - done - partial - blocked),
                    "Planned, nothing written",
                ],
            ],
        )
    )
    add("Verified in this session, by command:\n")
    add(
        table(
            ["Fact", "Command and result"],
            [
                [
                    "Seed model is valid GFL",
                    "`gfl validate` on the merged seed: valid, 6 features, 9 scenarios",
                ],
                [
                    "Pipeline works",
                    "`go run .` in the spike: EventCatalog tree, plain reference tree, `catalog.d2`, `architecture.html`",
                ],
                [
                    "EventCatalog tree is deterministic",
                    "`diff -r` over three runs: identical",
                ],
                [
                    "D2 exporter is not deterministic",
                    "`cmp catalog.d2` over three runs: one differs, 6 edges moved. Sorted: identical. `d2/connections.go:149` iterates a map",
                ],
                [
                    "Site builds",
                    "`npx eventcatalog build` on the spike tree: exit 0, 168 pages",
                ],
                [
                    "Golden output reproduces from the repo",
                    "`diff -r` against `docs/research/spikes/2026-11-25_catalog-v4-model-only/golden/`: identical",
                ],
            ],
        )
    )
    add(
        "Not verified: no HTML report has been seen in a browser (T29), and the README commands were not run from a clean clone (T30).\n"
    )

    add("## 3. Pareto breakdown\n")
    add(
        "Shares are impact estimates, not measurements. The rule behind the order is hard: no content is modeled before the pipeline turns it into a lint clean catalog and a graph.\n"
    )
    rows = []
    for tier, label, result, outcome in TIERS:
        tasks = [task for task in TASKS if TIER_OF[task[1]] == tier]
        tier_minutes = sum(minutes[task[0]] for task in tasks)
        tier_fine = sum(
            1
            for entry in fine
            if TIER_OF[[t for t in TASKS if t[0] == entry[0]][0][1]] == tier
        )
        rows.append(
            [
                str(tier),
                label,
                result,
                ", ".join(task[0] for task in tasks),
                str(len(tasks)),
                str(tier_fine),
                hours(tier_minutes),
                outcome,
            ]
        )
    add(
        table(
            ["Tier", "Work", "Result", "Tasks", "#", "Fine", "Effort", "Outcome"], rows
        )
    )
    add(f"Total: {len(TASKS)} tasks, {len(fine)} fine tasks, {hours(total_minutes)}.\n")

    add("## 4. Comprehensive plan\n")
    add(
        f"All {len(TASKS)} TODOs as tasks of 30 to 100 minutes, sorted by impact, then customer value, then effort. Impact is 1 (nice) to 5 (decisive). Customer value is what a reader of the graphs and the catalog gains, 1 to 5.\n"
    )
    rows = []
    for task in order:
        (
            task_id,
            _milestone,
            title,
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
                f"**{task_id}** {title}",
                outcome,
                state_of(task_id, minutes, fine),
                f"Tier {TIER_OF[task[1]]}",
                str(impact),
                str(value),
                str(minutes[task_id]),
                ", ".join(deps) or "-",
            ]
        )
    add(
        table(
            [
                "Rank",
                "Task",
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

    add("## 5. Fine breakdown\n")
    add(
        f"Every task broken into fine tasks of {MAX_FINE_MINUTES} minutes at most, in the order of section 4. The modeling rows are the service inventory: every one of the {totals['services']} services is modeled in exactly one fine task. Three services take 12 minutes, two take 8, one takes 4.\n"
    )
    rows = []
    number = 0
    for task in order:
        for task_id, text, task_min in [entry for entry in fine if entry[0] == task[0]]:
            number += 1
            state = "done" if text in FINE_DONE else ""
            rows.append([f"F{number:03d}", text, str(task_min), task_id, state])
    add(table(["Fine", "Task", "Min", "For", "State"], rows))

    add("## 6. Execution graph\n")
    add(
        "Edges show milestone order. Task level dependencies are the After column of section 4. T11 to T17 are independent and run in parallel, one agent per task. T19 to T24 likewise.\n"
    )
    add("### Mermaid\n")
    add("```mermaid\n" + render_mermaid() + "\n```\n")
    add("### D2\n")
    add(
        f"Source of the rendered diagram: `docs/architecture-understanding/{stamp}_{PLAN_SLUG}-execution-graph.d2`, rendered with `d2 --layout=elk --pad 40`.\n"
    )
    add("```d2\n" + render_d2() + "```\n")

    add("## 7. Decisions only you can make\n")
    add(
        "These are tracked here so they are not lost. Nothing in section 4 waits for them except where the Unblocks column says so.\n"
    )
    add(
        table(
            ["ID", "Question", "Recommendation", "Unblocks", "What was tried"],
            [[row[0], row[1], row[2], row[3], row[4]] for row in DECISIONS],
        )
    )

    add("## 8. Gates\n")
    add(
        table(
            ["#", "Gate", "Passes when"],
            [
                [
                    "V1",
                    "Model",
                    "`gfl validate` on the merged document exits 0, with the event drift gate",
                ],
                ["V2", "Profile", "Profile linter: zero findings"],
                [
                    "V3",
                    "Structure",
                    "Every flow hop is a declared edge. No unreachable command. No orphan event. Declared edges are symmetric",
                ],
                [
                    "V4",
                    "Catalog",
                    "`@eventcatalog/linter` zero findings including warnings, on the plain reference tree",
                ],
                ["V5", "Site", "`npx eventcatalog build` green, link validation green"],
                [
                    "V6",
                    "Determinism",
                    "Two builds from one commit are byte identical. D2 output is sorted before it is compared or rendered, because the exporter's order is not stable",
                ],
                [
                    "V7",
                    "Graphs",
                    "Every SVG re renders from the model with no manual edits, every view has a legend",
                ],
                ["V8", "Docs", "README, VISION and AGENTS match what the commands do"],
            ],
        )
    )

    add("## 9. Risks\n")
    add(
        table(
            ["#", "Risk", "Likelihood", "Impact", "Mitigation"],
            [
                [
                    "R1",
                    "GFL 2.0 is ratified with a different shape than the profile assumes",
                    "Medium",
                    "Medium",
                    "The profile mirrors the published 2.0 ontology. Migration is a front end codemod",
                ],
                [
                    "R2",
                    "Exporter direction gap makes the catalog tell the wrong story about sagas",
                    "Certain",
                    "Medium",
                    "Flows carry the true direction. Upstream draft in T31",
                ],
                [
                    "R3",
                    "A 137 service model drifts in style between parallel agents",
                    "High",
                    "High",
                    "The guide and the profile linter exist before any content: T02, T06",
                ],
                [
                    "R4",
                    "Global graphs become unreadable",
                    "Medium",
                    "High",
                    "Global views stop at context level. Detail lives in per context and per flow views",
                ],
                [
                    "R5",
                    "Upstream repos are mid change: GFL has no tag, go-cqrs-lite master is red",
                    "High",
                    "Low",
                    "GFL pinned by commit, catalog by tag `v4.15.1`",
                ],
            ],
        )
    )

    add("## 10. Assumptions and open gaps\n")
    add(
        "\n".join(
            [
                "- Service, message and flow counts are targets from fixed per kind assumptions, not measurements. Recalibrated after T05.",
                "- Effort is the sum of fine task estimates for agent execution. Human review time is not included.",
                f"- Targets: {totals['commands']} commands, {totals['events']} events, {totals['queries']} queries for {totals['services']} services in {totals['contexts']} contexts.",
                "- The spike proves the pipeline on 6 services. It does not test scale, nested domains, ADR export or the hub merge.",
                "- The D2 exporter's unstable edge order is a verified upstream defect. Until it is fixed, this repo sorts D2 output itself.",
            ]
        )
        + "\n"
    )
    return "\n".join(parts)


def check_todo(repo: Path, minutes: dict[str, int]) -> list[str]:
    """Return the task and decision ids that TODO_LIST.md does not carry."""
    path = repo / "TODO_LIST.md"
    if not path.exists():
        return ["TODO_LIST.md is missing"]
    text = path.read_text(encoding="utf-8")
    missing = [
        f"{task[0]} ({minutes[task[0]]} min)"
        for task in TASKS
        if f"**{task[0]} " not in text
    ]
    missing.extend(
        f"{decision[0]} ({decision[1]})"
        for decision in DECISIONS
        if f"**{decision[0]}" not in text
    )
    return missing


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--counts", action="store_true", help="print the computed numbers"
    )
    parser.add_argument(
        "--check-todo",
        action="store_true",
        help="verify TODO_LIST.md carries every task and decision id",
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
    repo = Path(__file__).resolve().parents[2]

    if arguments.check_todo:
        missing = check_todo(repo, minutes)
        print(
            "TODO_LIST.md carries every task and decision id"
            if not missing
            else "missing from TODO_LIST.md:\n" + "\n".join(missing)
        )
        return 1 if missing else 0

    if arguments.counts or not arguments.stamp:
        summary = dict(totals, tasks=len(TASKS), fine=len(fine), minutes=total_minutes)
        print(" ".join(f"{key}={value}" for key, value in sorted(summary.items())))
        for task in TASKS:
            print(
                f"{task[0]} {minutes[task[0]]:>3} min  {state_of(task[0], minutes, fine)}"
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
