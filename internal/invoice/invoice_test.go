package invoice

import (
	"net/url"
	"testing"
)

func TestBuildFromValues(t *testing.T) {
	t.Parallel()

	values := url.Values{
		"invoice_number":   {"INV-1001"},
		"issue_date":       {"2026-03-16"},
		"due_date":         {"2026-03-23"},
		"currency":         {"ngn"},
		"seller_name":      {"Acme Creative"},
		"customer_name":    {"Beta Ventures"},
		"tax_rate":         {"7.5"},
		"discount":         {"50"},
		"item_description": {"Design retainer", "Hosting"},
		"item_unit":        {"month", "year"},
		"item_qty":         {"2", "1"},
		"item_unit_price":  {"150", "85.5"},
	}

	inv, err := BuildFromValues(values)
	if err != nil {
		t.Fatalf("BuildFromValues() error = %v", err)
	}

	if inv.Currency != "NGN" {
		t.Fatalf("currency = %q, want %q", inv.Currency, "NGN")
	}

	if len(inv.Items) != 2 {
		t.Fatalf("items length = %d, want 2", len(inv.Items))
	}

	if inv.Items[0].Serial != 1 || inv.Items[1].Serial != 2 {
		t.Fatalf("unexpected serial numbers: %+v", inv.Items)
	}

	if inv.Subtotal != 385.50 {
		t.Fatalf("subtotal = %.2f, want 385.50", inv.Subtotal)
	}

	if inv.TaxAmount != 28.91 {
		t.Fatalf("tax amount = %.2f, want 28.91", inv.TaxAmount)
	}

	if inv.GrandTotal != 364.41 {
		t.Fatalf("grand total = %.2f, want 364.41", inv.GrandTotal)
	}
}

func TestBuildFromValuesRequiresItems(t *testing.T) {
	t.Parallel()

	_, err := BuildFromValues(url.Values{})
	if err == nil {
		t.Fatal("expected error when no items are supplied")
	}
}

func TestFormatMoney(t *testing.T) {
	t.Parallel()

	got := FormatMoney("usd", 12345.6)
	if got != "USD 12,345.60" {
		t.Fatalf("FormatMoney() = %q, want %q", got, "USD 12,345.60")
	}
}