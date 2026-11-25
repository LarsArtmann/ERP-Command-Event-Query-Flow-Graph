"""Single source of truth for every number in the ERP blueprint plans.

Change the data here, then run `python3 scripts/plan/render_plan.py --counts`
to see the numbers, or `python3 scripts/plan/render_plan.py <stamp>` to write
the plan and its execution graph.
"""

from __future__ import annotations

KIND = {"A": "aggregate", "S": "saga", "P": "policy", "R": "projection", "G": "gateway", "X": "external"}

GROUPS = [
    ("Sell", "Sell side: win, price, order"),
    ("Buy", "Buy side: source, order, receive"),
    ("Operate", "Operate: stock, ship, make, inspect"),
    ("Finance", "Finance: bill, collect, pay, report"),
    ("People & Work", "People and work: workforce, projects"),
    ("Platform", "Platform: shared services every context uses"),
]

# (context, group, ring, [(service, kind)])
CONTEXTS = [
    ("Customers", "Sell", 1, [("Customer", "A"), ("CustomerCreditProfile", "A"), ("CreditStandingPolicy", "P"), ("CustomerDirectory", "R"), ("CustomerCreditStanding", "R"), ("CustomersGateway", "G")]),
    ("Products", "Sell", 1, [("Product", "A"), ("PriceList", "A"), ("PricingPolicy", "P"), ("ProductCatalog", "R"), ("PricePreview", "R"), ("ProductsGateway", "G")]),
    ("SalesOrders", "Sell", 1, [("SalesOrder", "A"), ("OrderFulfillmentSaga", "S"), ("OpenOrders", "R"), ("OrderHistory", "R"), ("SalesBackoffice", "G")]),
    ("Suppliers", "Buy", 1, [("Supplier", "A"), ("SupplierDirectory", "R"), ("SuppliersGateway", "G")]),
    ("Purchasing", "Buy", 1, [("PurchaseRequisition", "A"), ("PurchaseOrder", "A"), ("OpenPurchaseOrders", "R"), ("PurchasingGateway", "G")]),
    ("Inventory", "Operate", 1, [("StockItem", "A"), ("StockLevels", "R"), ("AvailableToPromise", "R"), ("StockValuation", "R"), ("InventoryGateway", "G")]),
    ("Logistics", "Operate", 2, [("Shipment", "A"), ("PickList", "A"), ("WarehouseTask", "A"), ("ShipmentTracking", "R"), ("CarrierIntegration", "X"), ("LogisticsGateway", "G")]),
    ("Manufacturing", "Operate", 2, [("WorkOrder", "A"), ("Routing", "A"), ("MrpPolicy", "P"), ("ProductionSchedule", "R"), ("ManufacturingGateway", "G")]),
    ("Quality", "Operate", 2, [("InspectionLot", "A"), ("NonConformanceReport", "A"), ("QualityBoard", "R"), ("QualityGateway", "G")]),
    ("Invoicing", "Finance", 1, [("Invoice", "A"), ("CreditNote", "A"), ("InvoiceNumberPolicy", "P"), ("InvoiceDelivery", "S"), ("DunningRun", "S"), ("AccountsReceivableLedger", "R"), ("InvoicingGateway", "G")]),
    ("Treasury", "Finance", 1, [("BankAccount", "A"), ("Payment", "A"), ("BankStatement", "A"), ("CashPosition", "R"), ("LiquidityForecast", "R"), ("BankIntegration", "X"), ("TreasuryGateway", "G")]),
    ("GeneralLedger", "Finance", 1, [("ChartOfAccounts", "A"), ("FiscalPeriod", "A"), ("JournalEntry", "A"), ("TrialBalance", "R"), ("FinancialStatements", "R"), ("GeneralLedgerGateway", "G")]),
    ("AccountsPayable", "Finance", 1, [("SupplierInvoice", "A"), ("AccountsPayableLedger", "R"), ("PaymentProposal", "S"), ("AccountsPayableGateway", "G")]),
    ("FixedAssets", "Finance", 2, [("Asset", "A"), ("DepreciationRun", "S"), ("AssetRegister", "R"), ("FixedAssetsGateway", "G")]),
    ("Tax", "Finance", 2, [("TaxCode", "A"), ("TaxDeclaration", "A"), ("TaxPostingPolicy", "P"), ("TaxBase", "R"), ("TaxAuthority", "X"), ("TaxGateway", "G")]),
    ("Controlling", "Finance", 2, [("CostCenter", "A"), ("AllocationRun", "S"), ("CostCenterActuals", "R"), ("ProjectMargin", "R"), ("ControllingGateway", "G")]),
    ("Budgeting", "Finance", 2, [("Budget", "A"), ("BudgetCheckPolicy", "P"), ("BudgetVsActual", "R"), ("BudgetingGateway", "G")]),
    ("Workforce", "People & Work", 3, [("Employee", "A"), ("EmploymentContract", "A"), ("TimeOffRequest", "A"), ("PayrollRun", "S"), ("EmployeeDirectory", "R"), ("WorkforceGateway", "G")]),
    ("ProjectsAndServices", "People & Work", 2, [("Project", "A"), ("TimeSheet", "A"), ("ExpenseReport", "A"), ("ProjectBillingPolicy", "P"), ("ProjectProgress", "R"), ("ProjectsGateway", "G")]),
    ("IdentityAndAccess", "Platform", 1, [("User", "A"), ("Role", "A"), ("Tenant", "A"), ("UserDirectory", "R"), ("PermissionChecker", "R"), ("IdentityGateway", "G")]),
    ("Approvals", "Platform", 1, [("ApprovalRequest", "A"), ("ApprovalPolicy", "P"), ("ApprovalInbox", "R"), ("ApprovalsGateway", "G")]),
    ("Notifications", "Platform", 1, [("NotificationPreference", "A"), ("NotificationOutbox", "S"), ("NotificationLog", "R"), ("NotificationsGateway", "G")]),
    ("Configuration", "Platform", 1, [("NumberRange", "A"), ("SystemSetting", "A"), ("FeatureFlag", "A"), ("ConfigurationView", "R"), ("ConfigurationGateway", "G")]),
    ("Analytics", "Platform", 1, [("SalesKpis", "R"), ("FinanceKpis", "R"), ("InventoryKpis", "R"), ("AnalyticsGateway", "G")]),
    ("Documents", "Platform", 2, [("Document", "A"), ("DocumentTemplate", "A"), ("DocumentGenerationPolicy", "P"), ("DocumentArchive", "R"), ("DocumentsGateway", "G")]),
    ("AuditAndCompliance", "Platform", 3, [("AuditTrail", "R"), ("RetentionPolicy", "A"), ("DataErasureSaga", "S"), ("ComplianceReport", "R"), ("AuditGateway", "G")]),
    ("Integration", "Platform", 3, [("WebhookDelivery", "S"), ("InboundOrderIntake", "P"), ("PeppolChannel", "X"), ("EdiChannel", "X"), ("IntegrationLog", "R")]),
]

THIN = {"SalesOrder", "OrderFulfillmentSaga", "OpenOrders", "SalesBackoffice", "StockItem"}

# (id, title, group, variants)
FLOWS = [
    ("LeadToOrder", "Lead to order", "Sell", 2),
    ("OrderToCash", "Order to cash", "Sell", 3),
    ("OrderCancellation", "Order cancellation", "Sell", 2),
    ("OrderReturn", "Order return", "Sell", 1),
    ("CreditHoldRelease", "Credit hold and release", "Sell", 2),
    ("PurchaseToPay", "Purchase to pay", "Buy", 3),
    ("SupplierOnboarding", "Supplier onboarding", "Buy", 1),
    ("PurchaseApproval", "Purchase approval", "Buy", 2),
    ("GoodsReceipt", "Goods receipt", "Operate", 2),
    ("StockTransfer", "Stock transfer", "Operate", 1),
    ("CycleCount", "Cycle count", "Operate", 2),
    ("ReservationPromise", "Reservation promise", "Operate", 2),
    ("PickPackShip", "Pick, pack, ship", "Operate", 2),
    ("ProductionOrder", "Production order", "Operate", 2),
    ("QualityInspection", "Quality inspection", "Operate", 2),
    ("NonConformance", "Non conformance", "Operate", 1),
    ("InvoiceIssuance", "Invoice issuance", "Finance", 2),
    ("PaymentCollection", "Payment collection", "Finance", 3),
    ("Dunning", "Dunning", "Finance", 2),
    ("PaymentRun", "Payment run", "Finance", 2),
    ("BankReconciliation", "Bank reconciliation", "Finance", 2),
    ("CashForecasting", "Cash forecasting", "Finance", 1),
    ("CreditNote", "Credit note", "Finance", 1),
    ("MonthEndClose", "Month end close", "Finance", 1),
    ("FixedAssetLifecycle", "Fixed asset lifecycle", "Finance", 3),
    ("TaxDeclaration", "Tax declaration", "Finance", 1),
    ("CostAllocation", "Cost allocation", "Finance", 1),
    ("BudgetApproval", "Budget approval", "Finance", 2),
    ("EmployeeOnboarding", "Employee onboarding", "People & Work", 1),
    ("TimeOffApproval", "Time off approval", "People & Work", 2),
    ("PayrollRun", "Payroll run", "People & Work", 2),
    ("ProjectBilling", "Project billing", "People & Work", 2),
    ("ExpenseApproval", "Expense approval", "People & Work", 2),
    ("UserOnboarding", "User onboarding", "Platform", 2),
    ("ApprovalRoundTrip", "Approval round trip", "Platform", 2),
    ("NumberAllocation", "Number allocation", "Platform", 2),
    ("WebhookDelivery", "Webhook delivery", "Platform", 2),
    ("DataErasure", "Data erasure request", "Platform", 1),
    ("InboundOrderIntake", "Inbound order intake", "Platform", 2),
]

# Commands, events and queries owned per service kind. Targets, calibrated on the thin slice.
OWNED = {"A": (5, 5, 0), "S": (0, 2, 0), "P": (0, 0, 0), "R": (0, 0, 3), "G": (0, 0, 0), "X": (0, 0, 0)}

MILESTONES = [
    ("M0", "Foundations"),
    ("M1", "Thin slice end to end"),
    ("M2", "Transaction spine"),
    ("M3", "Full ERP breadth"),
    ("M4", "Publish and feed back"),
]

# id, milestone, title, outcome, impact (1-5), customer value (1-5), deps, contexts, flows, fine tasks
TASKS = [
    ("T01", "M0", "Repo foundation", "Skeleton, living docs and a flake that lint and format from day one", 3, 3, [], [], [], [
        ("Directory skeleton: model/, schemas/, cmd/, internal/", 10),
        ("README, VISION, AGENTS, DOMAIN_LANGUAGE first pass", 12),
        ("flake.nix: BuildFlow lint and format apps", 12),
        ("CI workflow skeleton: validate, build, lint, site", 10),
        ("Repo truth pass: every stated command exists or is marked planned", 10)]),
    ("T02", "M0", "Modeling guide: the CQRS profile for GFL 1.0", "One documented way to write a context that agents can follow in parallel", 5, 5, ["T01"], [], [], [
        ("Service rules: kinds, metadata, relationships", 12),
        ("Step grammar: decision, trigger, flow scenarios", 12),
        ("Naming: contexts, services, commands, events, queries", 12),
        ("Edge ownership: declare once on the emitting side", 12),
        ("Worked example and anti patterns", 10),
        ("Map every guide rule to a lint rule", 10),
        ("Review the guide against the validated seed", 10)]),
    ("T03", "M0", "Manifest and message universe format", "blueprint.yaml and schemas/ defined, validated, versioned", 4, 4, ["T01"], [], [], [
        ("blueprint.yaml: system, groups, contexts, teams, versions", 12),
        ("schemas/ layout and file naming", 10),
        ("Universe to gfl event universe exporter", 12),
        ("Manifest validation with clear errors", 5)]),
    ("T04", "M0", "GFL in the toolchain", "Pinned gfl, merge step and validate gate run with one command", 5, 4, ["T01"], [], [], [
        ("Pin the GFL commit as a flake input", 12),
        ("Merge step: model/**/*.gfl to build/erp.gfl", 12),
        ("Validate and drift gate wiring", 12),
        ("export json step with stable output check", 12),
        ("Nix build of gfl verified locally", 12)]),
    ("T05", "M1", "Thin slice model", "SalesOrders, Inventory and the Order to Cash flow modeled", 5, 5, ["T02", "T04"], [], [], [
        ("Commit the validated seed", 5),
        ("SalesOrder decisions including the rejection branch", 12),
        ("OrderFulfillmentSaga triggers and compensation", 10),
        ("OpenOrders, OrderHistory, SalesBackoffice", 10),
        ("StockItem decisions", 10),
        ("OrderToCash flow variants", 10)]),
    ("T06", "M1", "Compiler core", "Causal model, GFL JSON front end and profile linter", 5, 5, ["T03", "T05"], [], [], [
        ("Causal model types: 5 node kinds, 5 edge kinds", 12),
        ("GFL JSON front end", 12),
        ("Lint R1: kinds, required metadata, MDX safe text", 12),
        ("Lint R2: step grammar", 12),
        ("Lint R3: every message id resolves, ids unique", 12),
        ("Decisions and triggers become produces and triggers edges", 12),
        ("Flow scenarios become typed hops", 10)]),
    ("T07", "M1", "Catalog build", "Causal model to catalog/v4 Builder to the existing exporters", 5, 5, ["T06"], [], [], [
        ("Services and messages", 12),
        ("Domains, teams, badges", 12),
        ("Flows with typed steps", 12),
        ("Data stores and entities", 12),
        ("Exporter wiring: default tree plus plain ref tree", 12),
        ("Deterministic output, sorted D2, catalog.index.json", 12)]),
    ("T08", "M1", "Gates", "Linter zero findings, warnings included, and a green site build on every change", 5, 5, ["T07"], [], [], [
        ("Lint tree with full severity rc", 12),
        ("Fix pass to zero findings including warnings", 12),
        ("eventcatalog build gate", 10),
        ("Nix check and CI job", 10),
        ("Resource diff: added, removed, changed", 10)]),
    ("T09", "M1", "Graph views v1", "Five views rendered as SVG with one semantic palette", 5, 5, ["T07"], [], [], [
        ("View spec and semantic palette", 12),
        ("System map", 12),
        ("Command graph", 12),
        ("Event graph", 12),
        ("Query graph", 12),
        ("Flow graphs", 12),
        ("SVG render with legends (D2 ELK and DOT)", 10)]),
    ("T10", "M1", "Catalog polish", "A catalog a newcomer can read: landing page, guide, ADRs", 4, 4, ["T08"], [], [], [
        ("Config: title, tagline, landing", 12),
        ("Custom doc: how to read this catalog", 12),
        ("ADR-001 event sourcing for every aggregate", 12),
        ("ADR-002 no synchronous calls between aggregates", 12),
        ("ADR-003 sagas and outbox across contexts", 12)]),
    ("T11", "M2", "Customers and Products", "Customer management and product master with pricing", 5, 5, ["T10"], ["Customers", "Products"], ["LeadToOrder", "OrderCancellation", "OrderReturn", "CreditHoldRelease"], []),
    ("T12", "M2", "Invoicing", "Invoices, credit notes, delivery, dunning, AR ledger", 5, 5, ["T10"], ["Invoicing"], ["InvoiceIssuance", "CreditNote", "Dunning"], [
        ("InvoiceNumberPolicy linked to NumberRange", 10)]),
    ("T13", "M2", "Treasury", "Bank accounts, payments, statements, cash position", 5, 5, ["T10"], ["Treasury"], ["PaymentCollection", "PaymentRun", "BankReconciliation", "CashForecasting"], []),
    ("T14", "M2", "Purchasing and Suppliers", "Requisition to purchase order, supplier master", 4, 4, ["T10"], ["Purchasing", "Suppliers"], ["PurchaseToPay", "SupplierOnboarding", "PurchaseApproval"], []),
    ("T15", "M2", "General Ledger and Accounts Payable", "Chart of accounts, journal entries, periods, supplier invoices", 5, 5, ["T10"], ["GeneralLedger", "AccountsPayable"], ["MonthEndClose"], []),
    ("T16", "M2", "Platform spine A", "Identity and access, approvals, notifications", 4, 4, ["T10"], ["IdentityAndAccess", "Approvals", "Notifications"], ["UserOnboarding", "ApprovalRoundTrip"], []),
    ("T17", "M2", "Platform spine B", "Configuration, analytics and the inventory read side", 4, 4, ["T10"], ["Configuration", "Analytics", "Inventory"], ["NumberAllocation"], []),
    ("T18", "M2", "Cross context flows and check rules v2", "Order to cash end to end, plus the five structural check rules", 5, 5, ["T11", "T12", "T13", "T14", "T15", "T16", "T17"], [], ["OrderToCash", "ReservationPromise"], [
        ("Rule: every flow hop is an existing edge", 12),
        ("Rule: unreachable commands and orphan events", 12),
        ("Rule: symmetry of declared edges and schema coverage", 12),
        ("Rule: saga cycles warning", 10),
        ("Gate wiring and CI", 12)]),
    ("T19", "M3", "Logistics and Quality", "Shipments, picks, warehouse tasks, inspections", 3, 3, ["T18"], ["Logistics", "Quality"], ["PickPackShip", "GoodsReceipt", "QualityInspection", "NonConformance"], []),
    ("T20", "M3", "Manufacturing and inventory depth", "Work orders, routing, MRP, stock transfers and counts", 3, 3, ["T18"], ["Manufacturing"], ["ProductionOrder", "StockTransfer", "CycleCount"], []),
    ("T21", "M3", "Fixed Assets, Tax and Controlling", "Asset lifecycle, tax base and declaration, cost allocation", 3, 3, ["T18"], ["FixedAssets", "Tax", "Controlling"], ["FixedAssetLifecycle", "TaxDeclaration", "CostAllocation"], []),
    ("T22", "M3", "Budgeting and Projects and Services", "Budget checks, project billing, expenses", 3, 3, ["T18"], ["Budgeting", "ProjectsAndServices"], ["BudgetApproval", "ProjectBilling", "ExpenseApproval"], []),
    ("T23", "M3", "Workforce and Documents", "Employees, contracts, payroll, document generation", 3, 3, ["T18"], ["Workforce", "Documents"], ["EmployeeOnboarding", "TimeOffApproval", "PayrollRun"], []),
    ("T24", "M3", "Audit and Integration", "Audit trail, erasure, webhooks, EDI and Peppol intake", 3, 3, ["T18"], ["AuditAndCompliance", "Integration"], ["WebhookDelivery", "DataErasure", "InboundOrderIntake"], []),
    ("T25", "M3", "Universe schemas and examples", "Every message has a schema and an example payload", 4, 4, ["T19", "T20", "T21", "T22", "T23", "T24"], [], [], [
        ("Sell and Buy schemas", 12),
        ("Operate schemas", 12),
        ("Finance schemas", 12),
        ("People and Work schemas", 12),
        ("Platform schemas", 12),
        ("Schema lint against best-practices/schema-required, examples validated", 12)]),
    ("T26", "M3", "Graph views v2, ADR set, ubiquitous language", "Lifecycle and saga graphs, ownership map, twelve ADRs, language per domain", 3, 4, ["T18"], [], [], [
        ("Aggregate lifecycle graphs", 12),
        ("Saga graphs", 12),
        ("Team ownership map", 12),
        ("Global system map at full scale, plus the catalog architecture graph measured", 12),
        ("ADR set grown to twelve", 12),
        ("Ubiquitous language per domain", 12)]),
    ("T27", "M4", "Publish and feed back", "Static site, hub recipe, final upstream packs, leg C verdict", 4, 4, ["T25", "T26"], [], [], [
        ("Static site build artifact", 10),
        (".eventcatalog-hub.json recipe", 10),
        ("README and VISION truth pass", 10),
        ("GFL 2.0 requirements pack with full model evidence", 12),
        ("catalog/v4 packs updated with full model evidence", 12),
        ("Leg C verdict: typespec-eventsourcing spike", 12),
        ("Plan close out note", 10)]),
    ("T28", "M0", "Evidence and plan hygiene", "Spike, golden output and plan data live in the repo; reports are reproducible", 4, 3, [], [], [], [
        ("Move the spike into docs/research/spikes with a README", 8),
        ("Commit one run as golden output and verify it reproduces", 6),
        ("Plan data and renderer in scripts/plan", 12),
        ("Annotate the HTML plan amendment with its time", 4),
        ("README and AGENTS truth pass", 8),
        ("TODO_LIST: map the status report items to task ids", 4)]),
    ("T29", "M0", "Browser check of HTML reports", "The plan was seen rendered once and what looked wrong was fixed", 3, 3, [], [], [], [
        ("Screenshot the plan in a headless browser", 10),
        ("Check diagram scaling and legibility on the dark page", 10),
        ("Fix and re-splice", 10)]),
    ("T30", "M0", "README get started from a clean clone", "The README commands work for someone without this machine's state", 3, 2, [], [], [], [
        ("Clone next to the GFL checkout into a temp dir", 10),
        ("Run the get started commands", 10),
        ("Fix the README where they fail", 10)]),
    ("T31", "M2", "Upstream issue drafts", "Five drafts ready to file, each with evidence from this repo", 4, 4, ["T28"], [], [], [
        ("catalog/v4: honor direction for commands and queries", 12),
        ("catalog/v4: message triggers with conditions", 12),
        ("catalog/v4: deterministic D2 edge order", 6),
        ("GFL: domain qualified module path and a tag", 12),
        ("GFL: resolve Import across files", 12),
        ("Review every draft against the source it cites", 12)]),
]

SHORT = {
    "T01": "Repo foundation", "T02": "Modeling guide", "T03": "Manifest, schemas", "T04": "GFL toolchain",
    "T05": "Thin slice model", "T06": "Compiler core", "T07": "Catalog build", "T08": "Gates",
    "T09": "Graph views v1", "T10": "Catalog polish", "T11": "Customers, Products", "T12": "Invoicing",
    "T13": "Treasury", "T14": "Purchasing, Suppliers", "T15": "GL, AP", "T16": "Platform A",
    "T17": "Platform B", "T18": "Flows, check rules", "T19": "Logistics, Quality",
    "T20": "Manufacturing", "T21": "Assets, Tax, Controlling", "T22": "Budget, Projects",
    "T23": "Workforce, Documents", "T24": "Audit, Integration", "T25": "Universe schemas",
    "T26": "Views v2, ADRs", "T27": "Publish, feed back", "T28": "Evidence, plan hygiene",
    "T29": "Browser check", "T30": "README from clone", "T31": "Upstream drafts",
}

TIER_OF = {"M0": 1, "M1": 1, "M2": 2, "M3": 3, "M4": 4}
TIERS = [
    (1, "1%: prove", "51%", "The whole pipeline proven on real ERP content, with evidence in the repo. From here everything else is content, not machinery."),
    (2, "4%: spine", "64%", "The money paths: order to cash, purchase to pay, record to report, on the platform spine. Upstream drafts go out early because lead time is long."),
    (3, "20%: breadth", "80%", "Operations, finance depth, people, platform depth, schemas for every message, the remaining graph views, the checks nobody could run earlier."),
    (4, "the other 20%", "100%", "Publish, federate, hand the full evidence back to GFL and go-cqrs-lite, and give the code leg its verdict."),
]

MINUTES_PER_SERVICE = 4
MAX_FINE_MINUTES = 12
GRID = {"M0": 4, "M1": 3, "M2": 5, "M3": 4, "M4": 1}
AFTER = {"M1": "T02, T04 done", "M2": "T10 done", "M3": "T18 done", "M4": "T25, T26 done"}

# id, question, recommendation, what it unblocks, tried
DECISIONS = [
    ("Q1", "Approve the plan as written?", "Yes", "T01 onwards", "The pipeline is proven and now reproducible from the repo."),
    ("Q2", "Is catalog/v4 the compile target, not a writer in this repo?", "Yes", "T07", "Reuses a tested exporter; matches the GFL bridge freeze."),
    ("Q3", "GFL: shore 1.0 or pivot to 2.0?", "2.0", "T02, T06", "Owner agenda and worth verdict both leave the verdict to you."),
    ("Q4", "Where is the catalog site published, and may it be public?", "Own static site first, hub second", "T08, T27", "The hub needs a Forgejo mirror; nothing says whether the blueprint is public."),
    ("Q5", "Does the code leg get a spike?", "Only in T27", "T27", "The emitter cannot express order lines, money or sagas today."),
    ("Q6", "Which license does this repo get?", "Owner's choice", "Publishing, hub onboarding", "No LICENSE file. GFL is proprietary, go-cqrs-lite is MIT."),
    ("Q7", "Keep the names erp-graph and ERP Blueprint?", "Keep until T06", "T06", "Provisional names chosen during planning; renaming later is cheap until code exists."),
    ("Q8", "Allow headless Firefox for screenshots, or run that step in normal mode?", "Allow for this repo", "T29", "Firefox is blocked in yolo mode, so no HTML report was seen rendered."),
]
