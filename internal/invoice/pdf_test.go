package invoice

import (
	"bytes"
	"testing"
)

func TestWritePDF(t *testing.T) {
	t.Parallel()

	inv := Invoice{
		Number:    "INV-1001",
		IssueDate: "2026-03-16",
		DueDate:   "2026-03-23",
		Currency:  "USD",
		Seller: Party{
			Name:    "Acme Creative",
			Address: "12 Palm Avenue\nLagos",
			Email:   "billing@acme.test",
			Phone:   "+234 800 000 0000",
		},
		Customer: Party{
			Name:    "Beta Ventures",
			Address: "7 Marina Road\nAbuja",
		},
		Items: []Item{
			{
				Serial:      1,
				Description: "Monthly design retainer",
				Unit:        "month",
				Quantity:    2,
				UnitPrice:   150,
				Total:       300,
			},
		},
		Notes:      "Please make payment within 7 days.",
		Subtotal:   300,
		TaxRate:    7.5,
		TaxAmount:  22.5,
		Discount:   10,
		GrandTotal: 312.5,
	}

	var buffer bytes.Buffer
	if err := WritePDF(&buffer, inv); err != nil {
		t.Fatalf("WritePDF() error = %v", err)
	}

	if !bytes.HasPrefix(buffer.Bytes(), []byte("%PDF")) {
		t.Fatal("expected generated output to be a PDF document")
	}
}