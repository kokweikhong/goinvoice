package invoice

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Party struct {
	Name    string
	Address string
	Email   string
	Phone   string
}

type Item struct {
	Serial      int
	Description string
	Unit        string
	Quantity    float64
	UnitPrice   float64
	Total       float64
}

type Invoice struct {
	Number     string
	IssueDate  string
	DueDate    string
	Currency   string
	Seller     Party
	Customer   Party
	Items      []Item
	Notes      string
	Subtotal   float64
	TaxRate    float64
	TaxAmount  float64
	Discount   float64
	GrandTotal float64
}

func BuildFromValues(values url.Values) (Invoice, error) {
	inv := Invoice{
		Number:    strings.TrimSpace(values.Get("invoice_number")),
		IssueDate: strings.TrimSpace(values.Get("issue_date")),
		DueDate:   strings.TrimSpace(values.Get("due_date")),
		Currency:  strings.ToUpper(strings.TrimSpace(values.Get("currency"))),
		Notes:     strings.TrimSpace(values.Get("notes")),
		Seller: Party{
			Name:    strings.TrimSpace(values.Get("seller_name")),
			Address: strings.TrimSpace(values.Get("seller_address")),
			Email:   strings.TrimSpace(values.Get("seller_email")),
			Phone:   strings.TrimSpace(values.Get("seller_phone")),
		},
		Customer: Party{
			Name:    strings.TrimSpace(values.Get("customer_name")),
			Address: strings.TrimSpace(values.Get("customer_address")),
			Email:   strings.TrimSpace(values.Get("customer_email")),
			Phone:   strings.TrimSpace(values.Get("customer_phone")),
		},
	}

	if inv.Number == "" {
		inv.Number = defaultInvoiceNumber()
	}

	if inv.IssueDate == "" {
		inv.IssueDate = time.Now().Format("2006-01-02")
	}

	if inv.Currency == "" {
		inv.Currency = "USD"
	}

	taxRate, err := parseAmount(values.Get("tax_rate"))
	if err != nil {
		return Invoice{}, errors.New("tax rate must be a valid number")
	}
	if taxRate < 0 {
		return Invoice{}, errors.New("tax rate cannot be negative")
	}
	inv.TaxRate = round2(taxRate)

	discount, err := parseAmount(values.Get("discount"))
	if err != nil {
		return Invoice{}, errors.New("discount must be a valid number")
	}
	if discount < 0 {
		return Invoice{}, errors.New("discount cannot be negative")
	}
	inv.Discount = round2(discount)

	descriptions := values["item_description"]
	units := values["item_unit"]
	quantities := values["item_qty"]
	unitPrices := values["item_unit_price"]

	for index := 0; index < max(len(descriptions), len(units), len(quantities), len(unitPrices)); index++ {
		description := strings.TrimSpace(valueAt(descriptions, index))
		unit := strings.TrimSpace(valueAt(units, index))

		quantity, err := parseAmount(valueAt(quantities, index))
		if err != nil {
			return Invoice{}, fmt.Errorf("quantity must be numeric on line %d", index+1)
		}

		unitPrice, err := parseAmount(valueAt(unitPrices, index))
		if err != nil {
			return Invoice{}, fmt.Errorf("unit price must be numeric on line %d", index+1)
		}

		if description == "" && unit == "" && quantity == 0 && unitPrice == 0 {
			continue
		}

		if description == "" {
			return Invoice{}, fmt.Errorf("description is required on line %d", index+1)
		}

		if quantity <= 0 {
			return Invoice{}, fmt.Errorf("quantity must be greater than zero on line %d", index+1)
		}

		if unitPrice < 0 {
			return Invoice{}, fmt.Errorf("unit price cannot be negative on line %d", index+1)
		}

		if unit == "" {
			unit = "pcs"
		}

		item := Item{
			Serial:      len(inv.Items) + 1,
			Description: description,
			Unit:        unit,
			Quantity:    round2(quantity),
			UnitPrice:   round2(unitPrice),
		}
		item.Total = round2(item.Quantity * item.UnitPrice)
		inv.Items = append(inv.Items, item)
	}

	if len(inv.Items) == 0 {
		return Invoice{}, errors.New("add at least one invoice item")
	}

	inv.calculateTotals()
	return inv, nil
}

func (inv *Invoice) calculateTotals() {
	var subtotal float64
	for _, item := range inv.Items {
		subtotal += item.Total
	}

	inv.Subtotal = round2(subtotal)
	inv.TaxAmount = round2(inv.Subtotal * inv.TaxRate / 100)
	inv.GrandTotal = round2(inv.Subtotal + inv.TaxAmount - inv.Discount)

	if inv.GrandTotal < 0 {
		inv.GrandTotal = 0
	}
}

func FormatMoney(currency string, amount float64) string {
	formatted := formatWithCommas(round2(amount))
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		return formatted
	}

	return fmt.Sprintf("%s %s", currency, formatted)
}

func FormatDate(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "—"
	}

	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return value
	}

	return parsed.Format("02 Jan 2006")
}

func parseAmount(value string) (float64, error) {
	cleaned := strings.TrimSpace(strings.ReplaceAll(value, ",", ""))
	if cleaned == "" {
		return 0, nil
	}

	parsed, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, err
	}

	return parsed, nil
}

func formatWithCommas(value float64) string {
	formatted := fmt.Sprintf("%.2f", value)
	parts := strings.SplitN(formatted, ".", 2)
	integerPart := parts[0]
	fractionPart := parts[1]

	sign := ""
	if strings.HasPrefix(integerPart, "-") {
		sign = "-"
		integerPart = strings.TrimPrefix(integerPart, "-")
	}

	for index := len(integerPart) - 3; index > 0; index -= 3 {
		integerPart = integerPart[:index] + "," + integerPart[index:]
	}

	return sign + integerPart + "." + fractionPart
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func defaultInvoiceNumber() string {
	return fmt.Sprintf("INV-%s", time.Now().Format("20060102-150405"))
}

func valueAt(values []string, index int) string {
	if index >= len(values) {
		return ""
	}

	return values[index]
}

func max(values ...int) int {
	largest := 0
	for _, value := range values {
		if value > largest {
			largest = value
		}
	}

	return largest
}