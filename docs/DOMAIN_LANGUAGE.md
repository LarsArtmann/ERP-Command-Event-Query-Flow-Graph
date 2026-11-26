# Domain language

The words used in the model, the graphs, the catalog and every document. Use these words. If a
word is missing, add it here before using it.

## Modeling language

| Term              | Meaning                                                                                                                 |
| ----------------- | ----------------------------------------------------------------------------------------------------------------------- |
| GFL               | Graph Features Language. The modeling language this repo is written in.                                                 |
| Profile           | The documented way this repo uses GFL 1.0 to express CQRS: service kinds, edge ownership, step grammar, naming.         |
| Causal model      | The compiler's internal model: five node kinds and five edge kinds. GFL 2.0 has the same ontology.                      |
| Bounded context   | One coherent slice of the ERP with its own model, for example Invoicing. One GFL file, one EventCatalog sub domain.     |
| Group             | A set of related contexts: Sell, Buy, Operate, Finance, People and Work, Platform. One EventCatalog domain.             |
| Ring              | Modeling order. Ring 1 is the transaction spine, ring 2 operations and finance depth, ring 3 people and platform depth. |
| Service           | One unit that sends or receives messages. One GFL `Feature`.                                                            |
| Aggregate         | A service that owns a write model, handles commands and records events. One event stream per entity.                    |
| Saga              | A stateful service that observes events and dispatches commands across contexts.                                        |
| Policy            | A stateless service that observes one event and dispatches commands.                                                    |
| Projection        | A read model: a service that listens to events and answers queries.                                                     |
| Gateway           | The entry point actors use to submit commands and ask queries.                                                          |
| External system   | A system outside the ERP, such as a bank, a tax authority or a carrier.                                                 |
| Command           | A request to change state, named imperative: `order.place`. Can be rejected.                                            |
| Event             | An immutable fact, named past tense: `order.placed`.                                                                    |
| Query             | A request for information: `order.get`, `order.list_open`.                                                              |
| Message           | A command, an event or a query.                                                                                         |
| Universe          | The set of every message with its payload schema. Declared once under `schemas/`.                                       |
| Flow              | An ordered walk through the model for one business process.                                                             |
| Variant           | One path through a flow: the happy path, a rejection, a compensation. One scenario.                                     |
| Decision scenario | A scenario on an aggregate: a command is dispatched, then events are recorded or the command is rejected.               |
| Trigger scenario  | A scenario on a saga or policy: an event is observed, then commands are dispatched.                                     |
| produces          | Edge from a command to the events it can record.                                                                        |
| triggers          | Edge from an event to the commands it causes.                                                                           |
| projects          | Edge from an event to the query whose read model consumes it.                                                           |
| submits           | Edge from an actor to a command.                                                                                        |
| observes          | Edge from an actor to a query.                                                                                          |
| Manifest          | `blueprint.yaml`: system name, groups, contexts, teams, versions.                                                       |

## Graphs and catalog

| Term                 | Meaning                                                                                                                                              |
| -------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| View                 | One graph answering one question, for example the command graph.                                                                                     |
| Semantic palette     | One color per node kind in every view and in the catalog: command blue, event orange, query green, saga violet, projection dark green, actor yellow. |
| Plain reference tree | A second export of the catalog with bare ids in references. The linter reads this one; the site renders the default tree.                            |
| `catalog.index.json` | One entry per exported resource. Diff two of them to see what changed.                                                                               |
| Gate                 | A check that must pass before a change counts as done.                                                                                               |

## ERP

| Term                           | Meaning                                                                                                |
| ------------------------------ | ------------------------------------------------------------------------------------------------------ |
| Order to Cash                  | From a placed order to a booked payment: order, reserve, ship, invoice, collect.                       |
| Purchase to Pay                | From a need to a paid supplier: requisition, purchase order, goods receipt, supplier invoice, payment. |
| Record to Report               | From a business event to the financial statements: journal entry, period close, trial balance.         |
| Open item                      | An invoice or supplier invoice that is not yet fully paid or credited.                                 |
| Dunning                        | Reminding a customer about overdue open items, in escalating steps.                                    |
| Credit note                    | A document that reduces or reverses an invoice.                                                        |
| Payment run                    | A batch of outgoing payments prepared, approved and sent to the bank.                                  |
| Bank statement                 | The bank's record of transactions, matched against payments and receipts.                              |
| Cash position                  | Balance per bank account and currency at a point in time.                                              |
| Journal entry                  | The only way money moves in the ledger: debits and credits that sum to zero.                           |
| Chart of accounts              | The list of ledger accounts.                                                                           |
| Fiscal period                  | A month or quarter in the ledger that can be open or closed.                                           |
| Trial balance                  | Debit and credit totals per account, used to prove the ledger balances.                                |
| General Ledger                 | The ledger itself: journal entries and account balances.                                               |
| Accounts Receivable            | Money customers owe the company.                                                                       |
| Accounts Payable               | Money the company owes suppliers.                                                                      |
| Depreciation run               | Spreading the cost of an asset over its useful life, period by period.                                 |
| Cost center                    | A unit that costs are collected against.                                                               |
| Cost allocation                | Moving costs from where they arose to where they belong.                                               |
| Budget check                   | A policy that blocks or escalates spending above an approved budget.                                   |
| Available to promise           | Stock on hand minus reservations: what can still be sold.                                              |
| Reservation                    | Stock set aside for a specific order.                                                                  |
| Goods receipt                  | Recording that ordered goods arrived.                                                                  |
| Pick, pack, ship               | Warehouse steps that turn a confirmed order into a shipment.                                           |
| Work order                     | An order to produce something on a routing.                                                            |
| Material requirements planning | Calculating what to buy or make from demand, stock and bills of materials.                             |
| Bill of materials              | What a product is made of.                                                                             |
| Inspection lot                 | A sample checked against quality criteria.                                                             |
| Non conformance                | A finding that something does not meet its specification.                                              |
| Number range                   | The source of gapless document numbers, for example invoice numbers.                                   |
| Approval                       | A decision by a person that unblocks a business step.                                                  |
| Tenant                         | One company using the ERP. All data belongs to exactly one tenant.                                     |
