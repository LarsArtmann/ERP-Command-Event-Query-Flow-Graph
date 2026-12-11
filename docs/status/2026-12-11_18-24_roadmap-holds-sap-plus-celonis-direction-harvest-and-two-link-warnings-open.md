# Status: Roadmap holds the SAP plus Celonis direction; its harvest and two link warnings are open

Written 2026-12-11 18:24 CET (Friday) at HEAD `026b6a5`. The time is the `date` output at the start
of the request. The re-verification runs were made between 18:36 and 18:55 on `1437e70`. The two
commits between `1437e70` and `026b6a5` touch only `scripts/plan/plan_data.py` and
`scripts/plan/render_plan.py` (`git diff --stat`), so the results below hold for `026b6a5` too.

**Created:** 2026-12-11 18:24 CET · Crush session on `qwen3.6-35b-a3b-aggressive` (llama-chat);
three research sub-agents on `glm-5.3-flash` (z.ai) · backlog basis: this session's own work, plus
what it noticed in passing.

**Scope of verification.** This report covers one session and four requests from the owner: how this
repo compares to the Celonis platform; whether the ERP could make Celonis obsolete; put "what keeps
Celonis alive" into the roadmap as considerations, with the ambition "as good as any other SAP plus
Celonis"; and whether businesses have a common language for "blueprint process intelligence". It does
not audit the project. Everything about the project outside this session was noticed in passing and
is marked as such.

| Check                      | Command and place                                                                                                                 | Result                                                                                                                                                                    |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Working tree               | `git status --short` at 18:36 and 18:55                                                                                           | clean at both times                                                                                                                                                        |
| Go tree compiles           | `go build ./...` in the repo at 18:36, on `1437e70`                                                                               | exit 0                                                                                                                                                                     |
| Markdown formatting        | `buildflow -s dprint-format` at 18:36                                                                                            | detect passes, 0 findings                                                                                                                                                  |
| Links                      | `buildflow -s lychee` at 18:36                                                                                                    | passed with 2 warnings, both in `ROADMAP.md:78` and `ROADMAP.md:79`: sap.com answers `403 Forbidden`                                                                         |
| Python lint                | `buildflow -s ruff-check` at 18:36                                                                                                | passed with 827 findings (warning) in `scripts/plan/plan_data.py` and `scripts/plan/render_plan.py`; not analyzed                                                             |
| My four files in git       | `git log -- <file>`                                                                                                               | `ROADMAP.md` in `ea53dce`, `5ee397b`; `docs/DOMAIN_LANGUAGE.md` in `9514f8e`, `26b2b7b`; `README.md` and `AGENTS.md` in `ea53dce`                                           |
| Celonis statements         | raw `fetch` of eight celonis.com pages, 2026-12-10 and 2026-12-11                                                                   | every quote in the roadmap and the glossary was copied from fetched text                                                                                                    |
| Standards                  | raw `fetch` of omg.org, standards.ieee.org, ocel-standard.org, tf-pm.org and the manifesto PDF, 2026-12-10, late | names and versions copied from fetched text                                                                                                                                 |
| Vendor names               | raw `fetch` of three signavio.com pages and one appian.com page, 2026-12-11                                                       | product names confirmed in page text and page titles                                                                                                                        |
| Sub-agents                 | `agent_status`                                                                                                                    | all three delivered a report; none is running                                                                                                                              |

Not verified, and why:

- sap.com: every direct read returned 403. Its five statements in the roadmap were read by a research
  agent through a reader proxy and are labelled so (`ROADMAP.md:77`).
- gartner.com: bot wall. Both market names are known only from vendor pages that quote report titles.
- aris.com: my fetch returned an empty page. ARIS is left out of the docs.
- No test was run and no Go code was changed.
- Not run: `golangci-lint`, `erp-graph lint`, the EventCatalog build and linter, the full `buildflow`
  battery. The last full run was on 2026-12-10 20:05, on a tree that did not compile at that time.
- The other session's two reports from today (05:07 and 16:32) were not audited; only their titles
  and the first lines of the 05:07 report were read.
- The 827 ruff findings were counted, not read.

---

## 0. In one paragraph

The session answered four requests and wrote the answers into the repo. `ROADMAP.md` is new and holds
one theme, "As good as SAP plus Celonis": what the blueprint already gives, the SAP half (no measure
yet, six dimensions, what SAP says about itself, one gap), the Celonis half (eight considerations, C1
to C8) and five ideas that follow. `docs/DOMAIN_LANGUAGE.md` has a new section with twelve process
intelligence terms, each with sources and read dates. `README.md` and `AGENTS.md` point at the
roadmap. Everything is in git, through the auto-commit daemon only. Four things are open and this
session's: two link warnings from the roadmap, the harvest of this report into `TODO_LIST.md`, four
sentences in the roadmap that say more than their evidence, and the owner's word on SAP and Celonis
statements in a public repo.

---

## 1. Self review

### What did you forget?

1. **The link check.** I called the docs done after the formatting check only. `buildflow -s lychee`
   reports two warnings, both from my file (`ROADMAP.md:78`, `ROADMAP.md:79`): sap.com answers 403.
   The text says so, but the warnings will be in every gate run from now on and can hide a real dead
   link.
2. **The harvest.** Nothing from this session is in `TODO_LIST.md`. The repo's convention is a table
   "Where the status report items went" per report. This report has none. Stopped on purpose: the
   instruction was report, then wait.
3. **`CHANGELOG.md`.** It exists since today, written by another session, and holds only "Initial
   project structure". The roadmap and the twelve glossary terms are not in it.
4. **`VISION.md`.** Its "Where to read more" list (`VISION.md:128`) does not name `ROADMAP.md`.
5. **A public repo.** Both remotes are public (`AGENTS.md`, section Remotes). The roadmap names SAP
   and Celonis and quotes their lawsuit. I wrote that without stopping at "public". See question 1.
6. **The first answer's scope.** "How does this repo compare to Celonis" was answered without SAP
   Signavio, the closer comparison: an ERP vendor's own process intelligence product. I found it in
   the third step.
7. **Verify dates in chat.** The first two answers made statements about Celonis in chat without a
   "read on" date. The files carry the dates; the chat did not.

### What could you have done better?

1. **Research process.** Three parallel sub-agents on z.ai `glm-5.3-flash` made 98, 63 and many tool
   calls against bot walls. Two died on the provider's 5 hour limit, were resumed, were cut again by
   an application restart, and were resumed a second time. About 20 hours passed between dispatch
   and the last report. Every fact that stands as verified in the docs came from my own raw fetches
   afterwards. Better: agents for discovery only, a hard tool call cap in the first brief (I added
   one only at the resume), and the handful of raw fetches first.
2. **BuildFlow by guess.** I ran `buildflow format --check` for what I took as a format-only run; it
   ran a broad pipeline (1 min 23 s) and reported unrelated failures. I then guessed the step name
   `dprint` (unknown tool) before listing the providers. The order that works: `buildflow list
   providers`, then `-s dprint-format`.
3. **A lost exit code.** My first background command captured `${PIPESTATUS[0]}`; the tool shell has
   no `PIPESTATUS`, so the exit code printed empty. The log told the truth anyway.
4. **A stale source.** The first answer took the project state from `TODO_LIST.md` ("1 of 31 tasks
   ticked") and flagged the list as stale, instead of counting from the tree first.
5. **One sloppy edit.** A wrapped line in the roadmap got a leading space. Fixed in the next edit.
6. **Planned output shown as output.** The first comparison table listed nine graph views, the
   EventCatalog site and `llms.txt` under "Output". They are targets; none is built.
7. **Four sentences say more than their evidence** (all in `ROADMAP.md`):
   - `:57` "Four of the six end-to-end processes have a flow here under the same name": they are
     planned here. Only Order to Cash is modeled.
   - `:20` "Gartner rates it as a market": the evidence is a vendor page title that names a Gartner
     Magic Quadrant.
   - `:28` "Celonis has to rebuild such a history": my inference, not a Celonis statement.
   - `:127` to `:139` use "adherence" and `:185` uses "conformance" for one concept.

### What could you still improve?

Everything that is open and small is listed with an owner, an impact and an effort in section f:
the wording fixes (items 2 and 3), the harvest (item 4), the truth pass over README and TODO (item
5), the direct read of the SAP statements (item 6). The process improvements are in section e.

### Did you lie?

No. Four statements said more than their evidence:

1. First answer, row "Output": planned artifacts were shown as this repo's output.
2. First and third answer: "Gartner's Process Intelligence Platforms market". Known from vendor pages
   only.
3. Second answer: "Celonis has to rebuild that history from systems that keep only current state".
   A generalization of mine.
4. Second answer: the list of what keeps Celonis alive left out that SAP itself sells process
   intelligence. It went into the roadmap later; the chat answer was never corrected.

### Ghost systems, scope creep, split brains, tests

- **Ghost systems:** none created. Everything written is reachable: the roadmap from `README.md:88`
  and `AGENTS.md:13`, the glossary section from `ROADMAP.md:23`.
- **Scope creep:** the request was "add it to the roadmap as considerations". I also wrote the
  glossary section (the repo's rule: add a word before using it) and the two pointers. No code. I
  count that as in scope; the owner may not.
- **Split brains, small:** the owner's ambition is stated in `ROADMAP.md:12` and retold in
  `AGENTS.md:13`. The standards source list is in `ROADMAP.md:98` and again in
  `docs/DOMAIN_LANGUAGE.md:103`. Two words for one concept, see above.
- **Removed something useful:** no.
- **Tests:** none added; this session changed documents only. Noticed in passing: 35 Go files, tests
  in one package (`internal/naming`).
- **Inherited claims:** the Celonis statements were re-fetched raw. Of the agents' claims, the ones on
  reachable pages were re-fetched raw; the SAP ones could not be (403) and are labelled.

---

## 2. a) FULLY DONE

| Item                                                                                                                                        | Evidence                                                                                                                                                 | Scope                               |
| ------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
| `ROADMAP.md` created with one theme: SAP half, Celonis half (C1 to C8), five ideas that follow, a pointer to the non goals of `VISION.md`     | `ea53dce` (created), `5ee397b` (SAP facts, standards, link to the glossary); `buildflow -s dprint-format` detect passes at 18:36                           | `ROADMAP.md`                        |
| The owner's ambition recorded and made findable                                                                                            | `AGENTS.md:13`, `README.md:88`, both in `ea53dce`                                                                                                        | two one line pointers               |
| Twelve process intelligence terms with sources and read dates                                                                              | `docs/DOMAIN_LANGUAGE.md:86`, `9514f8e`, `26b2b7b`; dprint repair and verify passed at 16:21, detect at 18:36                                             | `docs/DOMAIN_LANGUAGE.md`           |
| Celonis statements verified by raw fetch                                                                                                   | eight pages fetched on 2026-12-10 and 2026-12-11; the links are in `ROADMAP.md:80` to `ROADMAP.md:96`                                                     | no file                             |
| Standards verified by raw fetch: BPMN 2.0.2 (OMG), IEEE 1849-2023 (XES), OCEL 2.0, the Process Mining Manifesto                             | fetched and read on 2026-12-10, late; links in `ROADMAP.md:98` and `docs/DOMAIN_LANGUAGE.md:103`                                                           | no file                             |
| The vocabulary question answered: the field is called process intelligence; "blueprint process intelligence" exists nowhere     | the terms are in the glossary section; the finding is in the chat summary of 2026-12-11                                                                  | `docs/DOMAIN_LANGUAGE.md`           |
| Two sub-agents resumed after a provider limit and an application restart; all three reports collected                                       | `agent_status`: none running                                                                                                                             | no file                             |

## 3. b) PARTIALLY DONE

| Item                            | What exists                                                           | What is missing                                                                                             | Blocker                                                 | Effort |
| ------------------------------- | --------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- | ------------------------------------------------------- | ------ |
| SAP statements in the roadmap   | two quotes with source URLs and read dates                            | a direct read; every tool read of sap.com returned 403                                                      | a browser, or the owner                                 | S      |
| Harvest of this session         | the long term part is in `ROADMAP.md` (C1 to C8, the ideas)            | nothing in `TODO_LIST.md`; no table "Where the status report items went" for this report                     | instruction: report, then wait                           | S      |
| Link check                      | the roadmap text says sap.com refuses direct reads                     | the two warnings appear in every run                                                                         | a `lychee.toml`, or links as plain text; not done        | S      |
| Precision of the roadmap        | every claim cluster has sources and dates                              | four sentences say more than their evidence (section 1)                                                      | none                                                    | S      |
| Vocabulary coverage             | twelve terms                                                          | the ARIS product name (agent reported, my fetch empty); Gartner's own definitions (bot wall)                 | both sites block tools                                  | S      |
| Public wording                  | the roadmap is written                                                | the owner has not said whether the SAP and Celonis statements may be public                                  | owner decision                                          | S      |
| `CHANGELOG.md`                  | the file exists since today                                           | no entry for the roadmap and the glossary section                                                           | none                                                    | S      |

## 4. c) NOT STARTED

Noticed in passing; nothing here was requested in this session.

- **Every idea on the roadmap:** the envelope ADR, the lint rule for business object ids, the
  conformance read model, the XES or OCEL export, a BPMN diagram per flow, the parity checklist,
  ideation to market. Why not: the request was considerations, not work. Priority: question 2.
- **From `TODO_LIST.md`** (38 unchecked, 1 ticked, read at 18:36): the rest of T01 (`flake.nix` and
  a CI workflow; `.github/workflows` is absent), T02 (`docs/MODELING_GUIDE.md` is absent), T08 to
  T27, and the eight decisions Q1 to Q8. Not re-verified one by one.
- **Expected by the documentation skills, absent here:** `FEATURES.md`, `docs/status/README.md`,
  `.docs-gates.json`.

## 5. d) TOTALLY FUCKED UP

| #  | What is broken or wrong                                                                                                                                                 | Severity                                     | Root cause                                                                          | Mitigation                                                            |
| -- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------- | ----------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| 1  | Two link warnings from my roadmap (`ROADMAP.md:78`, `ROADMAP.md:79`)                                                                                                    | Low, but it repeats in every gate run         | sap.com answers 403 to the link checker                                             | item 2 in section f                                                   |
| 2  | A public repo carries statements about SAP and Celonis, their lawsuit included, that the owner has not read (`ROADMAP.md:41` to `ROADMAP.md:47`, `ROADMAP.md:83` to `ROADMAP.md:86`) | The owner's call: reputation, legal           | I wrote what the research found and did not stop at "public"                        | question 1                                                            |
| 3  | Not mine. `TODO_LIST.md:15` lists `cmd/`, `internal/`, `schemas/` and the dprint config as missing; all four exist. `README.md:46` says "execution not started", `README.md:54` "Not built: the compiler", `README.md:83` "schemas (planned)". `go build ./...` exits 0 and `cmd/erp-graph` exists | High for every newcomer and agent: both files describe a tree that no longer exists | T01's "truth pass over README and AGENTS" was never done (the 2026-11-26 report says so too) | item 5 in section f                                                   |
| 4  | Not mine. 35 Go files, tests in one package (`internal/naming`)                                                                                                         | High for a compiler with 39 lint rules        | T06 has zero tests (the 2026-11-26 report says so too)                              | item 15 in section f                                                  |
| 5  | Not mine. 827 ruff findings (warning) in `scripts/plan/`                                                                                                               | Medium: a warning count this size hides new ones | not analyzed                                                                       | item 29 in section f                                                  |
| 6  | Git history since 2026-12-11 00:22 is 26 auto-commits with generic messages and one descriptive commit (`ea53dce`). The roadmap work cannot be found by message | Medium: unreadable history                   | the harness forbids a commit without an explicit request                            | item 9 in section e                                                   |
| 7  | Mine, process. About 20 hours between dispatching the research agents and their last report, for facts I then verified with about 20 raw fetches                        | Medium: a day of wall clock                  | no tool call cap in the first brief; two agents died on the provider limit           | section e, item 5                                                     |
| 8  | Not mine, machine. BuildFlow's preflight warns that its binary is stale (built at `b4156bb`, BuildFlow HEAD `b627e45`) and that its state DB is 1.31 GB                  | Low                                          | buildflow is installed from a local build                                           | item 42 in section f                                                  |

## 6. e) WHAT WE SHOULD IMPROVE

| #  | What is suboptimal                                                                                           | Impact                                                                        | Fix                                                                                                                                              |
| -- | ------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | A document change is called done after one check                                                              | two warnings shipped                                                           | for a markdown change run `buildflow -s dprint-format` and `buildflow -s lychee`, and read the findings section, not only the exit code            |
| 2  | Status reports stay in their file                                                                              | `TODO_LIST.md` reflects neither this session nor the two other reports of today | harvest each report when it is written: the table "Where the status report items went", then `render_plan.py --check-todo`                         |
| 3  | No index of reports, no archive, no docs gates config (4 reports; `docs/status/README.md` and `.docs-gates.json` absent) | nobody can tell which report is live                                             | adopt the docs gates: a `.docs-gates.json`, an index with a live reports table, an archive step                                                     |
| 4  | README and TODO describe a tree that no longer exists                                                         | every session starts from a wrong picture                                      | the truth pass of T01                                                                                                                             |
| 5  | Research by sub-agents without a cap                                                                          | a day lost on two reports                                                      | discovery-only briefs with a tool call cap; raw fetch for exact strings; `agent_send` after a provider limit                                         |
| 6  | The BuildFlow step names for documents are not written down                                                   | guesswork, two wrong commands                                                  | one note in `AGENTS.md`: `dprint-format`, `lychee`, `md-go-validator`, `docs-gates`; `buildflow format` runs more than formatting                   |
| 7  | Two words for one concept: adherence, conformance                                                              | the reader takes them for two things                                           | "conformance" in our texts, and one sentence that Celonis names its product Adherence                                                             |
| 8  | External claims have a read date, no re-verify date                                                            | they rot silently                                                               | one line in `AGENTS.md` with the next date for the Celonis and SAP statements                                                                       |
| 9  | Doc work lands in generic auto-commits                                                                          | unreadable history                                                              | ask for one explicit commit per finished document task                                                                                             |
| 10 | The rule "add a word to the domain language before using it" has no gate                                       | depends on memory                                                               | a review item: every new term in a document has a row                                                                                             |

## 7. f) Things to get done next

Sorted by impact. The first seven are this session's own loose ends and the decisions they need.

| #   | Task                                                                                                                                                               | Impact   | Effort   | Category                 |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------- | -------- | ------------------------ |
| 1   | Decide what may stay public: the SAP and Celonis statements in `ROADMAP.md` (keep, cut the litigation paragraph, or make the repo private)                            | Critical | S        | Decision                 |
| 2   | Silence the two sap.com link warnings: a `lychee.toml` that accepts 403 for `https://www.sap.com/`, or plain text instead of links                                   | High     | S        | Quality                  |
| 3   | Fix the four sentences in `ROADMAP.md` (`:20`, `:28`, `:57`, and one word for conformance)                                                                          | High     | S        | Documentation            |
| 4   | Harvest this report into `TODO_LIST.md`: a table "Where the status report items went", then `python3 scripts/plan/render_plan.py --check-todo`                       | High     | S        | Documentation            |
| 5   | Truth pass over `README.md` (`:46`, `:54`, `:83`) and `TODO_LIST.md:15`                                                                                             | High     | M        | Documentation            |
| 6   | Read the five SAP statements in a browser and replace "read by a research agent" with a direct confirmation, or correct them                                          | High     | S        | Documentation            |
| 7   | Decide question 2 (process intelligence as part of the product, or an ERP that any tool can mine): it sizes the Analytics context and decides Q5                      | High     | S        | Decision                 |
| 8   | ADR: the event envelope as a requirement of the blueprint (event id, occurred at, correlation id, causation id, actor). `docs/adr/` is empty                           | High     | M        | Feature                  |
| 9   | Lint rule: every event payload names the business object it belongs to                                                                                               | High     | M        | Feature                  |
| 10  | Decide whether a flow's variants are the complete set of allowed paths or examples (C4)                                                                              | High     | S        | Decision                 |
| 11  | Decide which flows cross the ERP's boundary, and model each handoff as an event (C1)                                                                                  | High     | M        | Feature                  |
| 12  | Decide Q3 (GFL 1.0 or 2.0) and Q4 (where the site is published); both are unchecked and sit in front of T02 and T06                                                   | High     | S        | Decision                 |
| 13  | The rest of T01: `flake.nix` and a CI workflow                                                                                                                       | High     | L        | Quality                  |
| 14  | T02: `docs/MODELING_GUIDE.md`                                                                                                                                        | High     | L        | Documentation            |
| 15  | T06: tests for `internal/compile` (one test package in the repo)                                                                                                     | High     | L        | Quality                  |
| 16  | Run the full `buildflow` battery once on the green tree and read the findings section                                                                                 | High     | S        | Quality                  |
| 17  | Model the conformance read model in Analytics, named with the word chosen in item 3; not built                                                                       | Medium    | M        | Feature                  |
| 18  | Decide how work outside commands enters the model: approvals, notes, communication as events (C2)                                                                    | Medium    | S        | Decision                 |
| 19  | Decide whether an AI agent is an actor in the profile (C5)                                                                                                           | Medium    | S        | Decision                 |
| 20  | Write the decision on actor level history against erasure and purpose limitation into the Audit and Compliance notes (C7)                                            | Medium    | S        | Documentation            |
| 21  | Ideation to market: add a flow and a context, or write the decision not to cover it                                                                                   | Medium    | M        | Feature                  |
| 22  | Build the SAP parity checklist per context on the six dimensions, counted from the plan data                                                                         | Medium    | L        | Documentation            |
| 23  | Add SAP Signavio Process Intelligence to the comparison (a research note or a roadmap paragraph)                                                                     | Medium    | M        | Documentation            |
| 24  | Design note: export of the event history as XES (IEEE 1849) or OCEL 2.0                                                                                              | Medium    | M        | Feature                  |
| 25  | Spike: derive one BPMN diagram from one GFL flow                                                                                                                     | Medium    | L        | Feature                  |
| 26  | Decide whether predictions (late payment, delivery delay, stock out) are named queries (C6)                                                                          | Medium    | S        | Decision                 |
| 27  | Adopt the docs gates: `.docs-gates.json`, `docs/status/README.md` with a live reports table, an archive step                                                          | Medium    | M        | Documentation            |
| 28  | Harvest the other two reports of today (05:07 and 16:32) into `TODO_LIST.md`                                                                                           | Medium    | S        | Documentation            |
| 29  | Repair the 827 ruff findings in `scripts/plan/` with `buildflow --fix` (whoever edits the plan data next)                                                             | Medium    | S        | Quality                  |
| 30  | Run `go run ./cmd/erp-graph lint` once and record the result; not run in this session                                                                                 | Medium    | S        | Quality                  |
| 31  | Write the benchmarks decision: reference flows as a baseline, no cross customer data (C8)                                                                            | Low       | S        | Documentation            |
| 32  | Add `ROADMAP.md` to "Where to read more" in `VISION.md:128`                                                                                                           | Low       | S        | Documentation            |
| 33  | Add the roadmap and the glossary section to `CHANGELOG.md` under Unreleased                                                                                           | Low       | S        | Documentation            |
| 34  | One home for the ambition: `AGENTS.md:13` points, `ROADMAP.md:12` states                                                                                              | Low       | S        | Documentation            |
| 35  | Keep the standards source list in one place (the glossary) and link to it from the roadmap                                                                           | Low       | S        | Documentation            |
| 36  | Set a re-verify date for the Celonis and SAP statements in `AGENTS.md`                                                                                                 | Low       | S        | Documentation            |
| 37  | Confirm the ARIS product name directly, or leave ARIS out for good                                                                                                    | Low       | S        | Documentation            |
| 38  | Get Gartner's own definitions (needs a login), or keep the wording "a Gartner Magic Quadrant is named for it"                                                         | Low       | S        | Documentation            |
| 39  | Decide where the glossary section "Process intelligence" lands in the catalog's ubiquitous language; it belongs to no domain today                                     | Low       | S        | Decision                 |
| 40  | Keep the evidence: a research note under `docs/research/` with the raw quotes and fetch dates behind the roadmap                                                      | Low       | M        | Documentation            |
| 41  | Write the BuildFlow step names for documents into `AGENTS.md`                                                                                                         | Low       | S        | Documentation            |
| 42  | Rebuild and reinstall the `buildflow` binary (preflight warning)                                                                                                       | Low       | S        | Quality                  |
| 43  | Cross-project lesson for the crush-config lessons file: research sub-agents need a cap and discovery-only briefs; exact strings need a raw fetch                      | Low       | S        | Documentation            |

## 8. g) Questions

1. **Public wording.** Both remotes of this repo are public. `ROADMAP.md` names SAP and Celonis and
   quotes their lawsuit (`ROADMAP.md:41` to `ROADMAP.md:47`). Should that stay as it is, stay without
   the litigation paragraph, or should the repo be private? I cannot tell what you want a customer or
   a competitor to read under your name.
2. **Product or ready.** "As good as SAP plus Celonis" can mean two things. (a) The ERP ships its own
   process intelligence, like SAP with Signavio: then this blueprint has to model the analysis
   product, which `VISION.md` lists as a non goal (no runtime). (b) The ERP is built so that its
   event history is complete and open, and any tool can mine it without extraction: then the
   roadmap's ideas 1, 2 and 4 are the whole job. I tried to infer it from the plan: the Analytics
   context has three KPI read models, which fits (b). Which one do you mean?
3. **Where new work goes.** The plan is a frozen snapshot with 31 task ids and says new open work
   lives in `TODO_LIST.md`. The items above are outside T01 to T31. Should they get new ids (T32
   onwards, or a second section), or wait in `ROADMAP.md` until the plan gets a new cut? I cannot
   tell which breakage you prefer: a TODO that leaves the plan's numbering, or a roadmap that
   collects bounded tasks.

---

Nothing was changed after this report. Waiting for instructions.
