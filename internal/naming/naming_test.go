package naming

import (
	"strings"
	"testing"
)

func TestWords(t *testing.T) {
	t.Parallel()

	tests := []struct {
		identifier string
		expected   []string
	}{
		{"SalesOrder", []string{"Sales", "Order"}},
		{"IdentityAndAccess", []string{"Identity", "And", "Access"}},
		{"EdiChannel", []string{"Edi", "Channel"}},
		{"SalesKpis", []string{"Sales", "Kpis"}},
		{"XMLParser", []string{"XML", "Parser"}},
		{"sales-core", []string{"sales", "core"}},
		{"order_fulfillment", []string{"order", "fulfillment"}},
		{"Treasury", []string{"Treasury"}},
		{"AvailableToPromise", []string{"Available", "To", "Promise"}},
		{"MrpPolicy", []string{"Mrp", "Policy"}},
	}

	for _, tc := range tests {
		if got := Words(tc.identifier); strings.Join(got, "|") != strings.Join(tc.expected, "|") {
			t.Errorf("Words(%q) = %v, want %v", tc.identifier, got, tc.expected)
		}
	}
}

func TestKebab(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"SalesOrder":        "sales-order",
		"IdentityAndAccess": "identity-and-access",
		"EdiChannel":        "edi-channel",
		"SalesKpis":         "sales-kpis",
		"sales-core":        "sales-core",
		"order_fulfillment": "order-fulfillment",
	}

	for identifier, expected := range tests {
		if got := Kebab(identifier); got != expected {
			t.Errorf("Kebab(%q) = %q, want %q", identifier, got, expected)
		}
	}
}

func TestTitle(t *testing.T) {
	t.Parallel()

	if got := Title("SalesOrder"); got != "Sales Order" {
		t.Errorf("Title(SalesOrder) = %q", got)
	}

	if got := Title("EdiChannel"); got != "Edi Channel" {
		t.Errorf("Title(EdiChannel) = %q", got)
	}
}

func TestIsSnake(t *testing.T) {
	t.Parallel()

	valid := []string{"order_placed", "line_2_added", "a"}
	invalid := []string{"OrderPlaced", "order.placed", "a__b", "a_", "", "2fa"}

	for _, identifier := range valid {
		if !IsSnake(identifier) {
			t.Errorf("IsSnake(%q) = false, want true", identifier)
		}
	}

	for _, identifier := range invalid {
		if IsSnake(identifier) {
			t.Errorf("IsSnake(%q) = true, want false", identifier)
		}
	}
}
