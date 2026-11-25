# Coeffect Validation Summary

Producer/consumer graph over declared events (derived from service sends/receives; explicit declarations win).

| Event | Producers | Consumers | Status |
| ----- | --------- | --------- | ------ |
| order.placed | SalesOrder | OpenOrders, OrderFulfillmentSaga | ok |
| order.confirmed | SalesOrder | OpenOrders | ok |
| order.cancelled | SalesOrder | OpenOrders | ok |
| inventory.reserved | StockItem | OrderFulfillmentSaga | ok |
| inventory.rejected | StockItem | OrderFulfillmentSaga | ok |

Validation: no dangling subscriptions
