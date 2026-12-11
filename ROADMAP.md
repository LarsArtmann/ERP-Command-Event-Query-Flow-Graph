# Roadmap

> Long-term direction and raw ideas. Items here are NOT actionable tasks.
> When an idea is refined into bounded work, it moves to TODO_LIST.md.

The stages M0 to M4 are in [VISION.md](VISION.md). This file holds the direction beyond them.

## Themes

### 1. As good as SAP plus Celonis

Owner direction, 2026-12-10: an ERP built from this blueprint should be as good as an SAP
installation with Celonis on top.

This repo stays a blueprint (see Non goals). Its part is to carry in the model what such an ERP
needs, so that no runtime built from it has to rediscover its own processes. The direction has two
halves and they are in different states: the Celonis half is a list of open considerations below,
and the SAP half has no measure yet.

The field has a name: process intelligence. Gartner rates it as a market, "Process Intelligence
Platforms" (the title of SAP Signavio's 2026 report page), and Celonis, SAP Signavio and Appian name
products this way. The words this theme uses are defined in the
[domain language](docs/DOMAIN_LANGUAGE.md#process-intelligence).

#### What the blueprint already gives an ERP built from it

- **The event log is the system of record.** Every fact is a typed, immutable event
  (`schemas/events/`). Celonis has to rebuild such a history: its Context Model "observes and
  infers operational reality" (platform page).
- **Case, activity, timestamp and actor exist.** go-cqrs-lite `event/v4` records an event id, the
  time an event occurred, a correlation id, a causation id and the actor for every event. The
  blueprint itself does not name these fields yet.
- **The designed process exists as text and is checked.** A flow in `model/flows/` is one scenario
  per variant, and every hop has to be a declared edge.

#### The SAP half: parity has no measure

"As good as SAP" is not defined. The blueprint covers business vocabulary: commands, events and
queries per context, and by principle nothing about storage, transports or deployment.

**The bar moved.** SAP acquired Signavio in 2021 and sells "SAP Signavio Process Intelligence".
SAP and Celonis are in court against each other: "In March 2025, Celonis sued SAP in federal
district court in San Francisco alleging that SAP engaged in anticompetitive practices that hinder
Celonis' ability to compete in the process mining market" (Celonis, June 5, 2025). Celonis still
lists SAP as a source system: "More than 600 teams around the world are actively using our Extractor
for SAP". So "SAP plus Celonis" today means an ERP with process intelligence built in, and that is
the bar.

What SAP says about itself, as a first reference point for a checklist:

- Scope: "hundreds of business processes across finance, supply chain, project and service
  management, and HR", with six end-to-end processes named: "order-to-cash, procure-to-pay,
  record-to-report, ideation-to-market, service excellence, and hire-to-retire".
- Localization: "Geographic coverage in more than 130 countries with more than 1,000 local versions in
  over 40 languages."

Four of the six end-to-end processes have a flow here under the same name (order to cash, purchase
to pay, record to report, hire to retire). Request to Service is close to service excellence. Ideation
to market has no counterpart.

Dimensions to assess before the claim can mean anything:

- Functional depth per context: what a context must do, not only which messages it has.
- Country and legal localization.
- Industry specifics.
- Migration away from the incumbent system.
- A runtime: interface, scale, reliability, security certifications.
- Support, partners and training.

Raw ideas:

- A parity checklist per context, so that "as good as" becomes a number that can be counted.
- A flow and a context for ideation to market (product ideas, launch, marketing), or a written
  decision that the ERP does not cover it.
- A code leg that proves the blueprint can run (the optional leg in VISION.md).

Sources. SAP statements were read by a research agent through a reader proxy on 2026-12-10,
because sap.com refuses direct reads: [S/4HANA](https://www.sap.com/products/erp/s4hana.html) and
[embedded localization](https://www.sap.com/products/embedded-localization.html). Read directly:
[Celonis legal update, June 5, 2025](https://www.celonis.com/news/press/legal-update-sap-agrees-to-not-interfere-with-celonis-extractor-in-antitrust-litigation),
[Celonis on its Extractor for SAP](https://www.celonis.com/blog/celonis-process-connectors-free-your-processes-and-fuel-your-ai-revolution),
[SAP completes the acquisition of Signavio](https://www.signavio.com/news/sap-acquisition-signavio/).
SAP's side was read by the agent too, on a page whose title was confirmed directly:
[SAP statement on a German patent ruling](https://www.signavio.com/sap-statement-on-german-patent-ruling-concerning-sap-signavio-process-intelligence/),
which speaks of "several ongoing disputes between SAP and Celonis, including patent actions
brought by SAP in Germany and the United States".

#### The Celonis half: considerations

Each consideration names what keeps Celonis alive, what this blueprint has today, and the question
to weigh. Statements about Celonis were read on its platform pages on 2026-12-10:
[platform](https://www.celonis.com/platform),
[Context Model](https://www.celonis.com/platform/context-model),
[analyze](https://www.celonis.com/platform/analyze),
[design](https://www.celonis.com/platform/design),
[operate](https://www.celonis.com/platform/operate).

The standards named below were read the same day: [BPMN](https://www.omg.org/spec/BPMN/),
[XES](https://standards.ieee.org/ieee/1849/10907/), [OCEL 2.0](https://ocel-standard.org/) and the
[Process Mining Manifesto](https://www.tf-pm.org/resources/manifesto).

**C1 Cross-system reach**

- Celonis: mines "the entire footprint of your business for an end-to-end understanding of your
  operations beyond any single system's boundaries" (Context Model page).
- Here: one ERP. External systems are services of kind `external` (5 planned), and Integration is
  a ring 3 context (webhooks, EDI, Peppol intake).
- To consider: the end-to-end process also runs through suppliers, customers, banks and carriers.
  Model each handoff as an event, so that a flow is traceable up to the ERP's boundary, and say
  which flows may cross that boundary.

**C2 Work that never enters a system**

- Celonis: "part of how the work happens doesn't even make it to any system - it lives on people's
  desktops, in chats, or in unstructured documents" (Context Model page).
- Here: the model knows commands and queries. Documents is a ring 2 context.
- To consider: people bypass a system when its path is slower than a spreadsheet. Weigh making the
  in-system path the fastest one, recording human work as commands (approvals, notes), and
  capturing communication as events. Decide how much of a process the ERP must own for the claim
  to hold.

**C3 Analysis product**

- Celonis: Process Explorer, Process Adherence Manager, Insight Explorer, Agent Report, custom
  apps, Notebook, and a marketplace with "hundreds of pre-built solutions" (analyze page).
- Here: the Analytics context is three KPI read models and a gateway (ring 1). There is no model
  of variants, waiting times or adherence.
- To consider: process read models (variants, waiting times, rework, adherence against declared
  flows), question answering over the model (the catalog's `llms.txt` is a first step), and
  whether a blueprint can specify an analysis product or only the data it needs.

**C4 Design, simulation and adherence**

- Celonis: "draft future-state BPMN models", Process Simulation, "compare current and target
  processes", and Process Adherence Manager to "compare actual execution against your redesigned
  process" (design page).
- Here: flows with declared variants (three in the thin slice). No simulation.
- To consider: decide whether a flow's variants are the complete set of allowed paths or examples,
  because adherence needs the first. BPMN is the standard notation for designed processes and the
  one Celonis drafts; GFL flows are the checked source, and the BPMN could be derived from them. A
  changed flow could be simulated against real event histories before anything is built.

**C5 Orchestration of people, systems and agents**

- Celonis: the Orchestration Engine brings "automations, workflows, AI agents, and human tasks"
  together under defined rules and guardrails, and feeds execution events back into its Context
  Model (operate page).
- Here: sagas and policies orchestrate commands between services, and Approvals is the human
  decision step (ring 1). Actors are human roles; an AI agent is not an actor in the model.
- To consider: AI agents as actors that submit commands under guardrails, the causal graph as the
  context they reason from, and human tasks inside flows.

**C6 Prediction**

- Celonis: "specialized foundation models" that "predict how your business could operate in the
  future" (platform page).
- Here: nothing.
- To consider: predictions from event history (late payment, delivery delay, stock out) as query
  results, and whether a blueprint should name them.

**C7 Independent verification and openness**

- Celonis: sits outside the systems it analyzes, and is "open by design to every agent, person,
  and system through MCP and open APIs" (Context Model page).
- Here: analytics inside the ERP would share every blind spot of its own event store. Audit and
  Compliance (ring 3) covers the audit trail and erasure.
- To consider: an open export of the event history in a standard event log format, so that an
  outside tool can audit the ERP's own process. Actor level history against erasure and purpose
  limitation: who may see which person did what, and for what purpose.

**C8 Benchmarks and ecosystem**

- Celonis: "deep process knowledge from over 2,500 deployments" (platform page) and a marketplace
  of prebuilt solutions.
- Here: 39 reference flows (a target) describe one company's processes. There is no data from
  other companies.
- To consider: the reference flows as a baseline inside the blueprint. Cross customer benchmarks
  only if a multi tenant product ever exists, and the privacy question before the data.

#### Ideas that follow from the considerations

- Fix the event envelope as a requirement of the blueprint (event id, time occurred, correlation
  id, causation id, actor), so that no runtime can drop it.
- A lint rule that every event names the business object it belongs to.
- A conformance read model in Analytics: it replays event streams against the declared flows and
  reports where the two differ. Modeled first, built by a runtime later.
- An export of the event history as an event log in a standard format: XES (IEEE 1849), or OCEL 2.0
  when several objects such as order, invoice and payment are linked. An outside tool can then audit
  the ERP's own process.
- A BPMN diagram for every flow, derived from the GFL, for readers who do not read GFL.

## Non-goals

The non goals in [VISION.md](VISION.md) apply unchanged. For this theme that means this repo
models and does not run: no runtime, no analytics engine and no process mining product are built
here. The blueprint carries what they need.
