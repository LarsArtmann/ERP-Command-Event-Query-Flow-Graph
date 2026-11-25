// Spike: prove that a model-only catalog (no Go message types) can be built
// with go-cqrs-lite's catalog builder and exported with its EventCatalog,
// D2 and architecture exporters. Scratch proof for the ERP blueprint plan.
package main

import (
	"fmt"
	"os"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/architecture"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/d2"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/eventcatalog"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4/schema"
)

type prop = schema.Property

func str(desc string) prop   { return prop{Type: "string", Description: desc} }
func int64(desc string) prop { return prop{Type: "integer", Format: "int64", Description: desc} }

func obj(desc string, props map[string]prop, required ...string) prop {
	return prop{Type: "object", Description: desc, Properties: props, Required: required}
}

func arr(desc string, item prop) prop { return prop{Type: "array", Description: desc, Items: &item} }

func object(props map[string]prop, required ...string) *schema.Schema {
	return &schema.Schema{Type: "object", Properties: props, Required: required}
}

func named(name, summary string) []catalog.MessageOption {
	return []catalog.MessageOption{catalog.WithName(name), catalog.WithSummary(summary)}
}

func cmd(id, name, summary string, sch *schema.Schema) catalog.MessageConfig {
	return catalog.CommandFromSchema(catalog.MessageID(id), sch, named(name, summary)...)
}

func evt(id, name, summary string, dir catalog.Direction, sch *schema.Schema) catalog.MessageConfig {
	return catalog.EventFromSchema(catalog.MessageID(id), dir, sch, named(name, summary)...)
}

func qry(id, name, summary string, sch *schema.Schema) catalog.MessageConfig {
	return catalog.QueryFromSchema(catalog.MessageID(id), sch, named(name, summary)...)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}

func main() {
	out := "out"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}

	money := obj("Monetary amount in minor units", map[string]prop{
		"amount":   int64("Amount in minor units, e.g. cents"),
		"currency": str("ISO 4217 code"),
	}, "amount", "currency")

	line := obj("One order line", map[string]prop{
		"lineNo":    int64("Line number, 1-based"),
		"productId": str("Product identifier"),
		"quantity":  int64("Ordered quantity"),
		"unitPrice": money,
		"lineTotal": money,
	}, "lineNo", "productId", "quantity", "unitPrice", "lineTotal")

	placeOrder := object(map[string]prop{
		"orderId":    str("Customer-facing order identifier chosen by the client"),
		"customerId": str("Customer identifier"),
		"placedAt":   str("Timestamp of placement"),
		"lines":      arr("Order lines, at least one", line),
	}, "orderId", "customerId", "placedAt", "lines")

	orderPlaced := object(map[string]prop{
		"orderId":    str("Order identifier"),
		"customerId": str("Customer identifier"),
		"placedAt":   str("Timestamp of placement"),
		"total":      money,
	}, "orderId", "customerId", "placedAt", "total")

	cancelOrder := object(map[string]prop{
		"orderId": str("Order identifier"),
		"reason":  str("Cancellation reason"),
	}, "orderId", "reason")

	confirmOrder := object(map[string]prop{"orderId": str("Order identifier")}, "orderId")

	reserveStock := object(map[string]prop{
		"stockItemId": str("Stock item identifier"),
		"quantity":    int64("Quantity to reserve"),
		"orderId":     str("Order identifier"),
	}, "stockItemId", "quantity", "orderId")

	getOrder := object(map[string]prop{"orderId": str("Order identifier")}, "orderId")
	listOpen := object(map[string]prop{"customerId": str("Optional customer filter")})

	b := catalog.NewBuilder("ERP Blueprint", "0.1.0")

	b.AddTeam(catalog.Team{ID: "sales-core", Name: "Sales Core"})
	b.AddTeam(catalog.Team{ID: "supply-core", Name: "Supply Core"})

	b.AddDataStore(catalog.DataStore{ID: "sales-order-event-store", Name: "Sales Order Event Store", Version: "1.0.0",
		Summary: "Append-only journal of sales order streams", ContainerType: "database", Technology: "sqlite", Authoritative: true})
	b.AddDataStore(catalog.DataStore{ID: "stock-item-event-store", Name: "Stock Item Event Store", Version: "1.0.0",
		Summary: "Append-only journal of stock item streams", ContainerType: "database", Technology: "sqlite", Authoritative: true})
	b.AddDataStore(catalog.DataStore{ID: "open-orders-db", Name: "Open Orders Read Model", Version: "1.0.0",
		Summary: "Projection of orders that are not closed", ContainerType: "database", Technology: "sqlite"})

	b.AddEntity(catalog.Entity{ID: "SalesOrder", Name: "Sales Order", Version: "1.0.0", AggregateRoot: true, Identifier: "orderId",
		Properties: []catalog.EntityProperty{
			{Name: "orderId", Type: "string", Required: true},
			{Name: "customerId", Type: "string", Required: true, References: "Customer", RelationType: "many-to-one"},
		}})
	b.AddEntity(catalog.Entity{ID: "StockItem", Name: "Stock Item", Version: "1.0.0", AggregateRoot: true, Identifier: "stockItemId"})

	// Commands and queries are registered on the handling service; senders
	// register the same message with Direction Sends.
	b.AddService("SalesOrder", "Sales Order", "0.1.0", "The sales order write model, one event stream per order",
		cmd("order.place", "Place Order", "Places a new sales order", placeOrder),
		cmd("order.cancel", "Cancel Order", "Cancels an open order", cancelOrder),
		cmd("order.confirm", "Confirm Order", "Confirms an order whose stock is reserved", confirmOrder),
		evt("order.placed", "Order Placed", "An order was placed", catalog.Sends, orderPlaced),
		evt("order.confirmed", "Order Confirmed", "Stock was reserved for the order", catalog.Sends, nil),
		evt("order.cancelled", "Order Cancelled", "An open order was cancelled", catalog.Sends, nil),
	)
	b.ConfigureService("SalesOrder",
		catalog.ServiceBadges(catalog.Badge{Content: "aggregate", BackgroundColor: "blue"}),
		catalog.ServiceOwners("sales-core"),
		catalog.ServiceWritesTo("sales-order-event-store"),
		catalog.ServiceEntities("SalesOrder"),
	)

	b.AddService("OrderFulfillmentSaga", "Order Fulfillment Saga", "0.1.0", "Reserves stock after an order is placed and confirms the order",
		evt("order.placed", "Order Placed", "An order was placed", catalog.Receives, nil),
		evt("inventory.reserved", "Stock Reserved", "Stock was reserved for an order line", catalog.Receives, nil),
		evt("inventory.rejected", "Stock Reservation Rejected", "Stock could not be reserved", catalog.Receives, nil),
	)
	b.ConfigureService("OrderFulfillmentSaga",
		catalog.ServiceBadges(catalog.Badge{Content: "saga", BackgroundColor: "purple"}),
		catalog.ServiceOwners("sales-core"),
	)

	b.AddService("StockItem", "Stock Item", "0.1.0", "The stock item write model, one event stream per product per warehouse",
		cmd("inventory.reserve", "Reserve Stock", "Reserves stock for an order", reserveStock),
		evt("inventory.reserved", "Stock Reserved", "Stock was reserved for an order line", catalog.Sends, nil),
		evt("inventory.rejected", "Stock Reservation Rejected", "Stock could not be reserved", catalog.Sends, nil),
	)
	b.ConfigureService("StockItem",
		catalog.ServiceBadges(catalog.Badge{Content: "aggregate", BackgroundColor: "blue"}),
		catalog.ServiceOwners("supply-core"),
		catalog.ServiceWritesTo("stock-item-event-store"),
		catalog.ServiceEntities("StockItem"),
	)

	b.AddService("OpenOrders", "Open Orders", "0.1.0", "Read model of orders that are not yet closed",
		evt("order.placed", "Order Placed", "An order was placed", catalog.Receives, nil),
		evt("order.confirmed", "Order Confirmed", "Stock was reserved for the order", catalog.Receives, nil),
		evt("order.cancelled", "Order Cancelled", "An open order was cancelled", catalog.Receives, nil),
		qry("order.get", "Get Order", "One order by identifier", getOrder),
		qry("order.list_open", "List Open Orders", "All orders that are not closed", listOpen),
	)
	b.ConfigureService("OpenOrders",
		catalog.ServiceBadges(catalog.Badge{Content: "projection", BackgroundColor: "green"}),
		catalog.ServiceOwners("sales-core"),
		catalog.ServiceReadsFrom("open-orders-db"),
	)

	b.AddService("SalesBackoffice", "Sales Backoffice", "0.1.0", "HTTP entry point of the sales back office",
	)
	b.ConfigureService("SalesBackoffice",
		catalog.ServiceBadges(catalog.Badge{Content: "gateway", BackgroundColor: "orange"}),
		catalog.ServiceOwners("sales-core"),
	)

	b.AddDomain("SalesOrders", "Sales Orders", "0.1.0", "Sales orders from placement to closure",
		"SalesOrder", "OrderFulfillmentSaga", "OpenOrders", "SalesBackoffice")
	b.ConfigureDomain("SalesOrders", catalog.DomainOwners("sales-core"))
	b.AddDomain("Inventory", "Inventory", "0.1.0", "Stock on hand, reservations and movements", "StockItem")
	b.ConfigureDomain("Inventory", catalog.DomainOwners("supply-core"))

	b.AddFlow(catalog.Flow{ID: "order-to-cash", Name: "Order to Cash", Version: "0.1.0", Summary: "From a placed order to a reserved order",
		Steps: []catalog.FlowStep{
			{ID: "s1", Title: "Sales clerk places the order", Actor: &catalog.FlowActor{Name: "Sales Clerk"}, NextStep: &catalog.FlowEdge{ID: "s2"}},
			{ID: "s2", Title: "Place Order", Message: &catalog.Ref{ID: "order.place"}, NextStep: &catalog.FlowEdge{ID: "s3"}},
			{ID: "s3", Title: "Sales Order decides", Service: &catalog.Ref{ID: "SalesOrder"}, NextStep: &catalog.FlowEdge{ID: "s4"}},
			{ID: "s4", Title: "Order Placed", Message: &catalog.Ref{ID: "order.placed"}, NextStep: &catalog.FlowEdge{ID: "s5"}},
			{ID: "s5", Title: "Fulfillment saga reacts", Service: &catalog.Ref{ID: "OrderFulfillmentSaga"}, NextStep: &catalog.FlowEdge{ID: "s6"}},
			{ID: "s6", Title: "Reserve Stock", Message: &catalog.Ref{ID: "inventory.reserve"}, NextStep: &catalog.FlowEdge{ID: "s7"}},
			{ID: "s7", Title: "Stock Reserved", Message: &catalog.Ref{ID: "inventory.reserved"}},
		}})

	// Sender-side registrations: the same message, registered on the sending
	// service with Direction Sends.
	reg := b.Registry()
	send := func(svc string, kind catalog.MessageKind, id, name, summary string) {
		reg.AddService(catalog.Service{ID: catalog.ServiceID(svc)})
		reg.AddCommand(catalog.ServiceID(svc), catalog.Message{Kind: kind, ID: catalog.MessageID(id), Name: catalog.Name(name), Version: "1.0.0", Summary: catalog.Summary(summary), Direction: catalog.Sends})
	}
	send("OrderFulfillmentSaga", catalog.CommandMessage, "inventory.reserve", "Reserve Stock", "Reserves stock for an order")
	send("OrderFulfillmentSaga", catalog.CommandMessage, "order.confirm", "Confirm Order", "Confirms an order whose stock is reserved")
	send("SalesBackoffice", catalog.CommandMessage, "order.place", "Place Order", "Places a new sales order")
	send("SalesBackoffice", catalog.CommandMessage, "order.cancel", "Cancel Order", "Cancels an open order")
	send("SalesBackoffice", catalog.QueryMessage, "order.get", "Get Order", "One order by identifier")
	send("SalesBackoffice", catalog.QueryMessage, "order.list_open", "List Open Orders", "All orders that are not closed")

	cat := b.Build()

	must(eventcatalog.NewExporter(out+"/eventcatalog").Export(cat))
	must(eventcatalog.NewExporter(out+"/eventcatalog-lint", eventcatalog.WithPlainRefIDs(), eventcatalog.WithSkipBootstrapFiles()).Export(cat))

	d2Text := d2.NewExporter("ERP Blueprint", "0.1.0").Export(cat)
	must(os.WriteFile(out+"/catalog.d2", []byte(d2Text), 0o644))

	html, err := architecture.NewExporter(architecture.WithTitle("ERP Blueprint"), architecture.WithDescription("Spike")).Export(cat)
	must(err)
	must(os.WriteFile(out+"/architecture.html", html, 0o644))

	fmt.Println("ok: EventCatalog MDX, D2 and architecture HTML written to", out)
}
