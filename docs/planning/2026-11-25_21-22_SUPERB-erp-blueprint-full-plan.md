# ERP blueprint: full plan, second cut

Written 2026-11-25 21-22 CET at HEAD `306429f`. Supersedes the task lists of the first cut, `docs/planning/2026-11-25_19-45-SUPERB-erp-blueprint-pareto-execution-plan.html`. That file stays as the design and evidence record: verified inputs, architecture, ERP map, modeling profile, graph views, catalog blueprint and risks. This file is the task plan.

Every count here is computed by `python3 scripts/plan/render_plan.py --counts` from `scripts/plan/plan_data.py`.

## 1. Why there is a second cut

The status report of 21:00 listed what the first cut got wrong. This cut fixes the planning part of it.

| Topic                   | First cut, 19:45                | Second cut                                                                                                          |
| ----------------------- | ------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| Tasks                   | 27                              | 31. T28 to T31 come from the status report items N01 to N10                                                         |
| Fine task size          | 15 min at most                  | 12 min at most                                                                                                      |
| Format                  | HTML                            | Markdown with a mermaid and a D2 execution graph                                                                    |
| Evidence                | Spike and plan script in `/tmp` | In the repo: `docs/research/spikes/`, `scripts/plan/`                                                               |
| Determinism             | Assumed                         | Measured. EventCatalog trees and the architecture page are byte identical across three runs. The D2 exporter is not |
| Decisions for the owner | 5                               | 8. License, names, browser permission added                                                                         |

## 2. Where it stands

| State       | Tasks | Meaning                                               |
| ----------- | ----- | ----------------------------------------------------- |
| Done        | 1     | Every fine task finished and verified in this session |
| Partial     | 2     | Something exists, the fine tasks say what is missing  |
| Blocked     | 1     | Needs an owner decision before anyone can start       |
| Not started | 27    | Planned, nothing written                              |

Verified in this session, by command:

| Fact                                   | Command and result                                                                                                      |
| -------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| Seed model is valid GFL                | `gfl validate` on the merged seed: valid, 6 features, 9 scenarios                                                       |
| Pipeline works                         | `go run .` in the spike: EventCatalog tree, plain reference tree, `catalog.d2`, `architecture.html`                     |
| EventCatalog tree is deterministic     | `diff -r` over three runs: identical                                                                                    |
| D2 exporter is not deterministic       | `cmp catalog.d2` over three runs: one differs, 6 edges moved. Sorted: identical. `d2/connections.go:149` iterates a map |
| Site builds                            | `npx eventcatalog build` on the spike tree: exit 0, 168 pages                                                           |
| Golden output reproduces from the repo | `diff -r` against `docs/research/spikes/2026-11-25_catalog-v4-model-only/golden/`: identical                            |

Not verified: no HTML report has been seen in a browser (T29), and the README commands were not run from a clean clone (T30).

## 3. Pareto breakdown

Shares are impact estimates, not measurements. The rule behind the order is hard: no content is modeled before the pipeline turns it into a lint clean catalog and a graph.

| Tier | Work          | Result | Tasks                                                           | #  | Fine | Effort  | Outcome                                                                                                                                           |
| ---- | ------------- | ------ | --------------------------------------------------------------- | -- | ---- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1    | 1%: prove     | 51%    | T01, T02, T03, T04, T05, T06, T07, T08, T09, T10, T28, T29, T30 | 13 | 69   | 12h 20m | The whole pipeline proven on real ERP content, with evidence in the repo. From here everything else is content, not machinery.                    |
| 2    | 4%: spine     | 64%    | T11, T12, T13, T14, T15, T16, T17, T18, T31                     | 9  | 57   | 10h 06m | The money paths: order to cash, purchase to pay, record to report, on the platform spine. Upstream drafts go out early because lead time is long. |
| 3    | 20%: breadth  | 80%    | T19, T20, T21, T22, T23, T24, T25, T26                          | 8  | 48   | 8h 52m  | Operations, finance depth, people, platform depth, schemas for every message, the remaining graph views, the checks nobody could run earlier.     |
| 4    | the other 20% | 100%   | T27                                                             | 1  | 7    | 1h 16m  | Publish, federate, hand the full evidence back to GFL and go-cqrs-lite, and give the code leg its verdict.                                        |

Total: 31 tasks, 181 fine tasks, 32h 34m.

## 4. Comprehensive plan

All 31 TODOs as tasks of 30 to 100 minutes, sorted by impact, then customer value, then effort. Impact is 1 (nice) to 5 (decisive). Customer value is what a reader of the graphs and the catalog gains, 1 to 5.

| Rank | Task                                                 | Outcome                                                                         | State                  | Tier   | Impact | Value | Min | After                             |
| ---- | ---------------------------------------------------- | ------------------------------------------------------------------------------- | ---------------------- | ------ | ------ | ----- | --- | --------------------------------- |
| 1    | **T13** Treasury                                     | Bank accounts, payments, statements, cash position                              | not started            | Tier 2 | 5      | 5     | 52  | T10                               |
| 2    | **T08** Gates                                        | Linter zero findings, warnings included, and a green site build on every change | not started            | Tier 1 | 5      | 5     | 54  | T07                               |
| 3    | **T05** Thin slice model                             | SalesOrders, Inventory and the Order to Cash flow modeled                       | partial (5 of 57 min)  | Tier 1 | 5      | 5     | 57  | T02, T04                          |
| 4    | **T12** Invoicing                                    | Invoices, credit notes, delivery, dunning, AR ledger                            | not started            | Tier 2 | 5      | 5     | 62  | T10                               |
| 5    | **T15** General Ledger and Accounts Payable          | Chart of accounts, journal entries, periods, supplier invoices                  | not started            | Tier 2 | 5      | 5     | 64  | T10                               |
| 6    | **T07** Catalog build                                | Causal model to catalog/v4 Builder to the existing exporters                    | not started            | Tier 1 | 5      | 5     | 72  | T06                               |
| 7    | **T11** Customers and Products                       | Customer management and product master with pricing                             | not started            | Tier 2 | 5      | 5     | 72  | T10                               |
| 8    | **T02** Modeling guide: the CQRS profile for GFL 1.0 | One documented way to write a context that agents can follow in parallel        | not started            | Tier 1 | 5      | 5     | 78  | T01                               |
| 9    | **T06** Compiler core                                | Causal model, GFL JSON front end and profile linter                             | not started            | Tier 1 | 5      | 5     | 82  | T03, T05                          |
| 10   | **T09** Graph views v1                               | Five views rendered as SVG with one semantic palette                            | not started            | Tier 1 | 5      | 5     | 82  | T07                               |
| 11   | **T18** Cross context flows and check rules v2       | Order to cash end to end, plus the five structural check rules                  | not started            | Tier 2 | 5      | 5     | 82  | T11, T12, T13, T14, T15, T16, T17 |
| 12   | **T04** GFL in the toolchain                         | Pinned gfl, merge step and validate gate run with one command                   | not started            | Tier 1 | 5      | 4     | 60  | T01                               |
| 13   | **T03** Manifest and message universe format         | blueprint.yaml and schemas/ defined, validated, versioned                       | not started            | Tier 1 | 4      | 4     | 39  | T01                               |
| 14   | **T14** Purchasing and Suppliers                     | Requisition to purchase order, supplier master                                  | not started            | Tier 2 | 4      | 4     | 52  | T10                               |
| 15   | **T10** Catalog polish                               | A catalog a newcomer can read: landing page, guide, ADRs                        | not started            | Tier 1 | 4      | 4     | 60  | T08                               |
| 16   | **T31** Upstream issue drafts                        | Five drafts ready to file, each with evidence from this repo                    | not started            | Tier 2 | 4      | 4     | 66  | T28                               |
| 17   | **T25** Universe schemas and examples                | Every message has a schema and an example payload                               | not started            | Tier 3 | 4      | 4     | 72  | T19, T20, T21, T22, T23, T24      |
| 18   | **T17** Platform spine B                             | Configuration, analytics and the inventory read side                            | not started            | Tier 2 | 4      | 4     | 76  | T10                               |
| 19   | **T27** Publish and feed back                        | Static site, hub recipe, final upstream packs, leg C verdict                    | not started            | Tier 4 | 4      | 4     | 76  | T25, T26                          |
| 20   | **T16** Platform spine A                             | Identity and access, approvals, notifications                                   | not started            | Tier 2 | 4      | 4     | 80  | T10                               |
| 21   | **T28** Evidence and plan hygiene                    | Spike, golden output and plan data live in the repo; reports are reproducible   | done                   | Tier 1 | 4      | 3     | 42  | -                                 |
| 22   | **T26** Graph views v2, ADR set, ubiquitous language | Lifecycle and saga graphs, ownership map, twelve ADRs, language per domain      | not started            | Tier 3 | 3      | 4     | 72  | T18                               |
| 23   | **T29** Browser check of HTML reports                | The plan was seen rendered once and what looked wrong was fixed                 | blocked (Q8)           | Tier 1 | 3      | 3     | 30  | -                                 |
| 24   | **T20** Manufacturing and inventory depth            | Work orders, routing, MRP, stock transfers and counts                           | not started            | Tier 3 | 3      | 3     | 44  | T18                               |
| 25   | **T01** Repo foundation                              | Skeleton, living docs and a flake that lint and format from day one             | partial (12 of 54 min) | Tier 1 | 3      | 3     | 54  | -                                 |
| 26   | **T19** Logistics and Quality                        | Shipments, picks, warehouse tasks, inspections                                  | not started            | Tier 3 | 3      | 3     | 64  | T18                               |
| 27   | **T22** Budgeting and Projects and Services          | Budget checks, project billing, expenses                                        | not started            | Tier 3 | 3      | 3     | 64  | T18                               |
| 28   | **T24** Audit and Integration                        | Audit trail, erasure, webhooks, EDI and Peppol intake                           | not started            | Tier 3 | 3      | 3     | 64  | T18                               |
| 29   | **T23** Workforce and Documents                      | Employees, contracts, payroll, document generation                              | not started            | Tier 3 | 3      | 3     | 68  | T18                               |
| 30   | **T21** Fixed Assets, Tax and Controlling            | Asset lifecycle, tax base and declaration, cost allocation                      | not started            | Tier 3 | 3      | 3     | 84  | T18                               |
| 31   | **T30** README get started from a clean clone        | The README commands work for someone without this machine's state               | not started            | Tier 1 | 3      | 2     | 30  | -                                 |

## 5. Fine breakdown

Every task broken into fine tasks of 12 minutes at most, in the order of section 4. The modeling rows are the service inventory: every one of the 137 services is modeled in exactly one fine task. Three services take 12 minutes, two take 8, one takes 4.

| Fine | Task                                                                                   | Min | For | State |
| ---- | -------------------------------------------------------------------------------------- | --- | --- | ----- |
| F001 | Model Treasury: BankAccount, Payment, BankStatement                                    | 12  | T13 |       |
| F002 | Model Treasury: CashPosition, LiquidityForecast, BankIntegration                       | 12  | T13 |       |
| F003 | Model Treasury: TreasuryGateway                                                        | 4   | T13 |       |
| F004 | Flows: PaymentCollection, PaymentRun, BankReconciliation, CashForecasting (8 variants) | 12  | T13 |       |
| F005 | Validate, profile lint, catalog diff, review                                           | 12  | T13 |       |
| F006 | Lint tree with full severity rc                                                        | 12  | T08 |       |
| F007 | Fix pass to zero findings including warnings                                           | 12  | T08 |       |
| F008 | eventcatalog build gate                                                                | 10  | T08 |       |
| F009 | Nix check and CI job                                                                   | 10  | T08 |       |
| F010 | Resource diff: added, removed, changed                                                 | 10  | T08 |       |
| F011 | Commit the validated seed                                                              | 5   | T05 | done  |
| F012 | SalesOrder decisions including the rejection branch                                    | 12  | T05 |       |
| F013 | OrderFulfillmentSaga triggers and compensation                                         | 10  | T05 |       |
| F014 | OpenOrders, OrderHistory, SalesBackoffice                                              | 10  | T05 |       |
| F015 | StockItem decisions                                                                    | 10  | T05 |       |
| F016 | OrderToCash flow variants                                                              | 10  | T05 |       |
| F017 | Model Invoicing: Invoice, CreditNote, InvoiceNumberPolicy                              | 12  | T12 |       |
| F018 | Model Invoicing: InvoiceDelivery, DunningRun, AccountsReceivableLedger                 | 12  | T12 |       |
| F019 | Model Invoicing: InvoicingGateway                                                      | 4   | T12 |       |
| F020 | Flows: InvoiceIssuance, CreditNote, Dunning (5 variants)                               | 12  | T12 |       |
| F021 | Validate, profile lint, catalog diff, review                                           | 12  | T12 |       |
| F022 | InvoiceNumberPolicy linked to NumberRange                                              | 10  | T12 |       |
| F023 | Model GeneralLedger: ChartOfAccounts, FiscalPeriod, JournalEntry                       | 12  | T15 |       |
| F024 | Model GeneralLedger: TrialBalance, FinancialStatements, GeneralLedgerGateway           | 12  | T15 |       |
| F025 | Model AccountsPayable: SupplierInvoice, AccountsPayableLedger, PaymentProposal         | 12  | T15 |       |
| F026 | Model AccountsPayable: AccountsPayableGateway                                          | 4   | T15 |       |
| F027 | Flows: MonthEndClose (1 variants)                                                      | 12  | T15 |       |
| F028 | Validate, profile lint, catalog diff, review                                           | 12  | T15 |       |
| F029 | Services and messages                                                                  | 12  | T07 |       |
| F030 | Domains, teams, badges                                                                 | 12  | T07 |       |
| F031 | Flows with typed steps                                                                 | 12  | T07 |       |
| F032 | Data stores and entities                                                               | 12  | T07 |       |
| F033 | Exporter wiring: default tree plus plain ref tree                                      | 12  | T07 |       |
| F034 | Deterministic output, sorted D2, catalog.index.json                                    | 12  | T07 |       |
| F035 | Model Customers: Customer, CustomerCreditProfile, CreditStandingPolicy                 | 12  | T11 |       |
| F036 | Model Customers: CustomerDirectory, CustomerCreditStanding, CustomersGateway           | 12  | T11 |       |
| F037 | Model Products: Product, PriceList, PricingPolicy                                      | 12  | T11 |       |
| F038 | Model Products: ProductCatalog, PricePreview, ProductsGateway                          | 12  | T11 |       |
| F039 | Flows: LeadToOrder, OrderCancellation, OrderReturn, CreditHoldRelease (7 variants)     | 12  | T11 |       |
| F040 | Validate, profile lint, catalog diff, review                                           | 12  | T11 |       |
| F041 | Service rules: kinds, metadata, relationships                                          | 12  | T02 |       |
| F042 | Step grammar: decision, trigger, flow scenarios                                        | 12  | T02 |       |
| F043 | Naming: contexts, services, commands, events, queries                                  | 12  | T02 |       |
| F044 | Edge ownership: declare once on the emitting side                                      | 12  | T02 |       |
| F045 | Worked example and anti patterns                                                       | 10  | T02 |       |
| F046 | Map every guide rule to a lint rule                                                    | 10  | T02 |       |
| F047 | Review the guide against the validated seed                                            | 10  | T02 |       |
| F048 | Causal model types: 5 node kinds, 5 edge kinds                                         | 12  | T06 |       |
| F049 | GFL JSON front end                                                                     | 12  | T06 |       |
| F050 | Lint R1: kinds, required metadata, MDX safe text                                       | 12  | T06 |       |
| F051 | Lint R2: step grammar                                                                  | 12  | T06 |       |
| F052 | Lint R3: every message id resolves, ids unique                                         | 12  | T06 |       |
| F053 | Decisions and triggers become produces and triggers edges                              | 12  | T06 |       |
| F054 | Flow scenarios become typed hops                                                       | 10  | T06 |       |
| F055 | View spec and semantic palette                                                         | 12  | T09 |       |
| F056 | System map                                                                             | 12  | T09 |       |
| F057 | Command graph                                                                          | 12  | T09 |       |
| F058 | Event graph                                                                            | 12  | T09 |       |
| F059 | Query graph                                                                            | 12  | T09 |       |
| F060 | Flow graphs                                                                            | 12  | T09 |       |
| F061 | SVG render with legends (D2 ELK and DOT)                                               | 10  | T09 |       |
| F062 | Flows: OrderToCash, ReservationPromise (5 variants)                                    | 12  | T18 |       |
| F063 | Validate, profile lint, catalog diff, review                                           | 12  | T18 |       |
| F064 | Rule: every flow hop is an existing edge                                               | 12  | T18 |       |
| F065 | Rule: unreachable commands and orphan events                                           | 12  | T18 |       |
| F066 | Rule: symmetry of declared edges and schema coverage                                   | 12  | T18 |       |
| F067 | Rule: saga cycles warning                                                              | 10  | T18 |       |
| F068 | Gate wiring and CI                                                                     | 12  | T18 |       |
| F069 | Pin the GFL commit as a flake input                                                    | 12  | T04 |       |
| F070 | Merge step: model/**/*.gfl to build/erp.gfl                                            | 12  | T04 |       |
| F071 | Validate and drift gate wiring                                                         | 12  | T04 |       |
| F072 | export json step with stable output check                                              | 12  | T04 |       |
| F073 | Nix build of gfl verified locally                                                      | 12  | T04 |       |
| F074 | blueprint.yaml: system, groups, contexts, teams, versions                              | 12  | T03 |       |
| F075 | schemas/ layout and file naming                                                        | 10  | T03 |       |
| F076 | Universe to gfl event universe exporter                                                | 12  | T03 |       |
| F077 | Manifest validation with clear errors                                                  | 5   | T03 |       |
| F078 | Model Purchasing: PurchaseRequisition, PurchaseOrder, OpenPurchaseOrders               | 12  | T14 |       |
| F079 | Model Purchasing: PurchasingGateway                                                    | 4   | T14 |       |
| F080 | Model Suppliers: Supplier, SupplierDirectory, SuppliersGateway                         | 12  | T14 |       |
| F081 | Flows: PurchaseToPay, SupplierOnboarding, PurchaseApproval (6 variants)                | 12  | T14 |       |
| F082 | Validate, profile lint, catalog diff, review                                           | 12  | T14 |       |
| F083 | Config: title, tagline, landing                                                        | 12  | T10 |       |
| F084 | Custom doc: how to read this catalog                                                   | 12  | T10 |       |
| F085 | ADR-001 event sourcing for every aggregate                                             | 12  | T10 |       |
| F086 | ADR-002 no synchronous calls between aggregates                                        | 12  | T10 |       |
| F087 | ADR-003 sagas and outbox across contexts                                               | 12  | T10 |       |
| F088 | catalog/v4: honor direction for commands and queries                                   | 12  | T31 |       |
| F089 | catalog/v4: message triggers with conditions                                           | 12  | T31 |       |
| F090 | catalog/v4: deterministic D2 edge order                                                | 6   | T31 |       |
| F091 | GFL: domain qualified module path and a tag                                            | 12  | T31 |       |
| F092 | GFL: resolve Import across files                                                       | 12  | T31 |       |
| F093 | Review every draft against the source it cites                                         | 12  | T31 |       |
| F094 | Sell and Buy schemas                                                                   | 12  | T25 |       |
| F095 | Operate schemas                                                                        | 12  | T25 |       |
| F096 | Finance schemas                                                                        | 12  | T25 |       |
| F097 | People and Work schemas                                                                | 12  | T25 |       |
| F098 | Platform schemas                                                                       | 12  | T25 |       |
| F099 | Schema lint against best-practices/schema-required, examples validated                 | 12  | T25 |       |
| F100 | Model Configuration: NumberRange, SystemSetting, FeatureFlag                           | 12  | T17 |       |
| F101 | Model Configuration: ConfigurationView, ConfigurationGateway                           | 8   | T17 |       |
| F102 | Model Analytics: SalesKpis, FinanceKpis, InventoryKpis                                 | 12  | T17 |       |
| F103 | Model Analytics: AnalyticsGateway                                                      | 4   | T17 |       |
| F104 | Model Inventory: StockLevels, AvailableToPromise, StockValuation                       | 12  | T17 |       |
| F105 | Model Inventory: InventoryGateway                                                      | 4   | T17 |       |
| F106 | Flows: NumberAllocation (2 variants)                                                   | 12  | T17 |       |
| F107 | Validate, profile lint, catalog diff, review                                           | 12  | T17 |       |
| F108 | Static site build artifact                                                             | 10  | T27 |       |
| F109 | .eventcatalog-hub.json recipe                                                          | 10  | T27 |       |
| F110 | README and VISION truth pass                                                           | 10  | T27 |       |
| F111 | GFL 2.0 requirements pack with full model evidence                                     | 12  | T27 |       |
| F112 | catalog/v4 packs updated with full model evidence                                      | 12  | T27 |       |
| F113 | Leg C verdict: typespec-eventsourcing spike                                            | 12  | T27 |       |
| F114 | Plan close out note                                                                    | 10  | T27 |       |
| F115 | Model IdentityAndAccess: User, Role, Tenant                                            | 12  | T16 |       |
| F116 | Model IdentityAndAccess: UserDirectory, PermissionChecker, IdentityGateway             | 12  | T16 |       |
| F117 | Model Approvals: ApprovalRequest, ApprovalPolicy, ApprovalInbox                        | 12  | T16 |       |
| F118 | Model Approvals: ApprovalsGateway                                                      | 4   | T16 |       |
| F119 | Model Notifications: NotificationPreference, NotificationOutbox, NotificationLog       | 12  | T16 |       |
| F120 | Model Notifications: NotificationsGateway                                              | 4   | T16 |       |
| F121 | Flows: UserOnboarding, ApprovalRoundTrip (4 variants)                                  | 12  | T16 |       |
| F122 | Validate, profile lint, catalog diff, review                                           | 12  | T16 |       |
| F123 | Move the spike into docs/research/spikes with a README                                 | 8   | T28 | done  |
| F124 | Commit one run as golden output and verify it reproduces                               | 6   | T28 | done  |
| F125 | Plan data and renderer in scripts/plan                                                 | 12  | T28 | done  |
| F126 | Annotate the HTML plan amendment with its time                                         | 4   | T28 | done  |
| F127 | README and AGENTS truth pass                                                           | 8   | T28 | done  |
| F128 | TODO_LIST: map the status report items to task ids                                     | 4   | T28 | done  |
| F129 | Aggregate lifecycle graphs                                                             | 12  | T26 |       |
| F130 | Saga graphs                                                                            | 12  | T26 |       |
| F131 | Team ownership map                                                                     | 12  | T26 |       |
| F132 | Global system map at full scale, plus the catalog architecture graph measured          | 12  | T26 |       |
| F133 | ADR set grown to twelve                                                                | 12  | T26 |       |
| F134 | Ubiquitous language per domain                                                         | 12  | T26 |       |
| F135 | Screenshot the plan in a headless browser                                              | 10  | T29 |       |
| F136 | Check diagram scaling and legibility on the dark page                                  | 10  | T29 |       |
| F137 | Fix and re-splice                                                                      | 10  | T29 |       |
| F138 | Model Manufacturing: WorkOrder, Routing, MrpPolicy                                     | 12  | T20 |       |
| F139 | Model Manufacturing: ProductionSchedule, ManufacturingGateway                          | 8   | T20 |       |
| F140 | Flows: ProductionOrder, StockTransfer, CycleCount (5 variants)                         | 12  | T20 |       |
| F141 | Validate, profile lint, catalog diff, review                                           | 12  | T20 |       |
| F142 | Directory skeleton: model/, schemas/, cmd/, internal/                                  | 10  | T01 |       |
| F143 | README, VISION, AGENTS, DOMAIN_LANGUAGE first pass                                     | 12  | T01 | done  |
| F144 | flake.nix: BuildFlow lint and format apps                                              | 12  | T01 |       |
| F145 | CI workflow skeleton: validate, build, lint, site                                      | 10  | T01 |       |
| F146 | Repo truth pass: every stated command exists or is marked planned                      | 10  | T01 |       |
| F147 | Model Logistics: Shipment, PickList, WarehouseTask                                     | 12  | T19 |       |
| F148 | Model Logistics: ShipmentTracking, CarrierIntegration, LogisticsGateway                | 12  | T19 |       |
| F149 | Model Quality: InspectionLot, NonConformanceReport, QualityBoard                       | 12  | T19 |       |
| F150 | Model Quality: QualityGateway                                                          | 4   | T19 |       |
| F151 | Flows: PickPackShip, GoodsReceipt, QualityInspection, NonConformance (7 variants)      | 12  | T19 |       |
| F152 | Validate, profile lint, catalog diff, review                                           | 12  | T19 |       |
| F153 | Model Budgeting: Budget, BudgetCheckPolicy, BudgetVsActual                             | 12  | T22 |       |
| F154 | Model Budgeting: BudgetingGateway                                                      | 4   | T22 |       |
| F155 | Model ProjectsAndServices: Project, TimeSheet, ExpenseReport                           | 12  | T22 |       |
| F156 | Model ProjectsAndServices: ProjectBillingPolicy, ProjectProgress, ProjectsGateway      | 12  | T22 |       |
| F157 | Flows: BudgetApproval, ProjectBilling, ExpenseApproval (6 variants)                    | 12  | T22 |       |
| F158 | Validate, profile lint, catalog diff, review                                           | 12  | T22 |       |
| F159 | Model AuditAndCompliance: AuditTrail, RetentionPolicy, DataErasureSaga                 | 12  | T24 |       |
| F160 | Model AuditAndCompliance: ComplianceReport, AuditGateway                               | 8   | T24 |       |
| F161 | Model Integration: WebhookDelivery, InboundOrderIntake, PeppolChannel                  | 12  | T24 |       |
| F162 | Model Integration: EdiChannel, IntegrationLog                                          | 8   | T24 |       |
| F163 | Flows: WebhookDelivery, DataErasure, InboundOrderIntake (5 variants)                   | 12  | T24 |       |
| F164 | Validate, profile lint, catalog diff, review                                           | 12  | T24 |       |
| F165 | Model Workforce: Employee, EmploymentContract, TimeOffRequest                          | 12  | T23 |       |
| F166 | Model Workforce: PayrollRun, EmployeeDirectory, WorkforceGateway                       | 12  | T23 |       |
| F167 | Model Documents: Document, DocumentTemplate, DocumentGenerationPolicy                  | 12  | T23 |       |
| F168 | Model Documents: DocumentArchive, DocumentsGateway                                     | 8   | T23 |       |
| F169 | Flows: EmployeeOnboarding, TimeOffApproval, PayrollRun (5 variants)                    | 12  | T23 |       |
| F170 | Validate, profile lint, catalog diff, review                                           | 12  | T23 |       |
| F171 | Model FixedAssets: Asset, DepreciationRun, AssetRegister                               | 12  | T21 |       |
| F172 | Model FixedAssets: FixedAssetsGateway                                                  | 4   | T21 |       |
| F173 | Model Tax: TaxCode, TaxDeclaration, TaxPostingPolicy                                   | 12  | T21 |       |
| F174 | Model Tax: TaxBase, TaxAuthority, TaxGateway                                           | 12  | T21 |       |
| F175 | Model Controlling: CostCenter, AllocationRun, CostCenterActuals                        | 12  | T21 |       |
| F176 | Model Controlling: ProjectMargin, ControllingGateway                                   | 8   | T21 |       |
| F177 | Flows: FixedAssetLifecycle, TaxDeclaration, CostAllocation (5 variants)                | 12  | T21 |       |
| F178 | Validate, profile lint, catalog diff, review                                           | 12  | T21 |       |
| F179 | Clone next to the GFL checkout into a temp dir                                         | 10  | T30 |       |
| F180 | Run the get started commands                                                           | 10  | T30 |       |
| F181 | Fix the README where they fail                                                         | 10  | T30 |       |

## 6. Execution graph

Edges show milestone order. Task level dependencies are the After column of section 4. T11 to T17 are independent and run in parallel, one agent per task. T19 to T24 likewise.

### Mermaid

```mermaid
flowchart TB
  subgraph m0["M0 Foundations"]
    direction LR
    t01["T01 Repo foundation"]
    t02["T02 Modeling guide"]
    t03["T03 Manifest, schemas"]
    t04["T04 GFL toolchain"]
    t28["T28 Evidence, plan hygiene"]
    t29["T29 Browser check"]
    t30["T30 README from clone"]
  end
  subgraph m1["M1 Thin slice end to end"]
    direction LR
    t05["T05 Thin slice model"]
    t06["T06 Compiler core"]
    t07["T07 Catalog build"]
    t08["T08 Gates"]
    t09["T09 Graph views v1"]
    t10["T10 Catalog polish"]
  end
  subgraph m2["M2 Transaction spine"]
    direction LR
    t11["T11 Customers, Products"]
    t12["T12 Invoicing"]
    t13["T13 Treasury"]
    t14["T14 Purchasing, Suppliers"]
    t15["T15 GL, AP"]
    t16["T16 Platform A"]
    t17["T17 Platform B"]
    t18["T18 Flows, check rules"]
    t31["T31 Upstream drafts"]
  end
  subgraph m3["M3 Full ERP breadth"]
    direction LR
    t19["T19 Logistics, Quality"]
    t20["T20 Manufacturing"]
    t21["T21 Assets, Tax, Controlling"]
    t22["T22 Budget, Projects"]
    t23["T23 Workforce, Documents"]
    t24["T24 Audit, Integration"]
    t25["T25 Universe schemas"]
    t26["T26 Views v2, ADRs"]
  end
  subgraph m4["M4 Publish and feed back"]
    direction LR
    t27["T27 Publish, feed back"]
  end
  m4 -->|"T02, T04 done"| m1
  m4 -->|"T10 done"| m2
  m4 -->|"T18 done"| m3
  m4 -->|"T25, T26 done"| m4
```

### D2

Source of the rendered diagram: `docs/architecture-understanding/2026-11-25_21-22_SUPERB-erp-blueprint-full-plan-execution-graph.d2`, rendered with `d2 --layout=elk --pad 40`.

```d2
direction: down

m0: "M0 Foundations" {
  grid-columns: 4
  t01: "T01\nRepo foundation"
  t02: "T02\nModeling guide"
  t03: "T03\nManifest, schemas"
  t04: "T04\nGFL toolchain"
  t28: "T28\nEvidence, plan hygiene"
  t29: "T29\nBrowser check"
  t30: "T30\nREADME from clone"
}

m1: "M1 Thin slice end to end" {
  grid-columns: 3
  t05: "T05\nThin slice model"
  t06: "T06\nCompiler core"
  t07: "T07\nCatalog build"
  t08: "T08\nGates"
  t09: "T09\nGraph views v1"
  t10: "T10\nCatalog polish"
}

m2: "M2 Transaction spine" {
  grid-columns: 5
  t11: "T11\nCustomers, Products"
  t12: "T12\nInvoicing"
  t13: "T13\nTreasury"
  t14: "T14\nPurchasing, Suppliers"
  t15: "T15\nGL, AP"
  t16: "T16\nPlatform A"
  t17: "T17\nPlatform B"
  t18: "T18\nFlows, check rules"
  t31: "T31\nUpstream drafts"
}

m3: "M3 Full ERP breadth" {
  grid-columns: 4
  t19: "T19\nLogistics, Quality"
  t20: "T20\nManufacturing"
  t21: "T21\nAssets, Tax, Controlling"
  t22: "T22\nBudget, Projects"
  t23: "T23\nWorkforce, Documents"
  t24: "T24\nAudit, Integration"
  t25: "T25\nUniverse schemas"
  t26: "T26\nViews v2, ADRs"
}

m4: "M4 Publish and feed back" {
  grid-columns: 1
  t27: "T27\nPublish, feed back"
}

m0 -> m1: "T02, T04 done"
m1 -> m2: "T10 done"
m2 -> m3: "T18 done"
m3 -> m4: "T25, T26 done"
```

## 7. Decisions only you can make

These are tracked here so they are not lost. Nothing in section 4 waits for them except where the Unblocks column says so.

| ID | Question                                                                 | Recommendation                    | Unblocks                   | What was tried                                                                       |
| -- | ------------------------------------------------------------------------ | --------------------------------- | -------------------------- | ------------------------------------------------------------------------------------ |
| Q1 | Approve the plan as written?                                             | Yes                               | T01 onwards                | The pipeline is proven and now reproducible from the repo.                           |
| Q2 | Is catalog/v4 the compile target, not a writer in this repo?             | Yes                               | T07                        | Reuses a tested exporter; matches the GFL bridge freeze.                             |
| Q3 | GFL: shore 1.0 or pivot to 2.0?                                          | 2.0                               | T02, T06                   | Owner agenda and worth verdict both leave the verdict to you.                        |
| Q4 | Where is the catalog site published, and may it be public?               | Own static site first, hub second | T08, T27                   | The hub needs a Forgejo mirror; nothing says whether the blueprint is public.        |
| Q5 | Does the code leg get a spike?                                           | Only in T27                       | T27                        | The emitter cannot express order lines, money or sagas today.                        |
| Q6 | Which license does this repo get?                                        | Owner's choice                    | Publishing, hub onboarding | No LICENSE file. GFL is proprietary, go-cqrs-lite is MIT.                            |
| Q7 | Keep the names erp-graph and ERP Blueprint?                              | Keep until T06                    | T06                        | Provisional names chosen during planning; renaming later is cheap until code exists. |
| Q8 | Allow headless Firefox for screenshots, or run that step in normal mode? | Allow for this repo               | T29                        | Firefox is blocked in yolo mode, so no HTML report was seen rendered.                |

## 8. Gates

| #  | Gate        | Passes when                                                                                                                                      |
| -- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| V1 | Model       | `gfl validate` on the merged document exits 0, with the event drift gate                                                                         |
| V2 | Profile     | Profile linter: zero findings                                                                                                                    |
| V3 | Structure   | Every flow hop is a declared edge. No unreachable command. No orphan event. Declared edges are symmetric                                         |
| V4 | Catalog     | `@eventcatalog/linter` zero findings including warnings, on the plain reference tree                                                             |
| V5 | Site        | `npx eventcatalog build` green, link validation green                                                                                            |
| V6 | Determinism | Two builds from one commit are byte identical. D2 output is sorted before it is compared or rendered, because the exporter's order is not stable |
| V7 | Graphs      | Every SVG re renders from the model with no manual edits, every view has a legend                                                                |
| V8 | Docs        | README, VISION and AGENTS match what the commands do                                                                                             |

## 9. Risks

| #  | Risk                                                                      | Likelihood | Impact | Mitigation                                                                         |
| -- | ------------------------------------------------------------------------- | ---------- | ------ | ---------------------------------------------------------------------------------- |
| R1 | GFL 2.0 is ratified with a different shape than the profile assumes       | Medium     | Medium | The profile mirrors the published 2.0 ontology. Migration is a front end codemod   |
| R2 | Exporter direction gap makes the catalog tell the wrong story about sagas | Certain    | Medium | Flows carry the true direction. Upstream draft in T31                              |
| R3 | A 137 service model drifts in style between parallel agents               | High       | High   | The guide and the profile linter exist before any content: T02, T06                |
| R4 | Global graphs become unreadable                                           | Medium     | High   | Global views stop at context level. Detail lives in per context and per flow views |
| R5 | Upstream repos are mid change: GFL has no tag, go-cqrs-lite master is red | High       | Low    | GFL pinned by commit, catalog by tag `v4.15.1`                                     |

## 10. Assumptions and open gaps

- Service, message and flow counts are targets from fixed per kind assumptions, not measurements. Recalibrated after T05.
- Effort is the sum of fine task estimates for agent execution. Human review time is not included.
- Targets: 235 commands, 255 events, 117 queries for 137 services in 27 contexts.
- The spike proves the pipeline on 6 services. It does not test scale, nested domains, ADR export or the hub merge.
- The D2 exporter's unstable edge order is a verified upstream defect. Until it is fixed, this repo sorts D2 output itself.
