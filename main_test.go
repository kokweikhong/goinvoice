package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHandleInvoiceDownload(t *testing.T) {
	t.Parallel()

	app, err := newApplication()
	if err != nil {
		t.Fatalf("newApplication() error = %v", err)
	}

	form := url.Values{
		"invoice_number":   {"INV-1001"},
		"issue_date":       {"2026-03-16"},
		"due_date":         {"2026-03-23"},
		"currency":         {"USD"},
		"seller_name":      {"Acme Creative"},
		"customer_name":    {"Beta Ventures"},
		"tax_rate":         {"7.5"},
		"discount":         {"10"},
		"item_description": {"Monthly design retainer"},
		"item_unit":        {"month"},
		"item_qty":         {"2"},
		"item_unit_price":  {"150"},
	}

	req := httptest.NewRequest(http.MethodPost, "/invoice/download", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	app.handleInvoiceDownload(recorder, req)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d, want %d", response.StatusCode, http.StatusOK)
	}

	if contentType := response.Header.Get("Content-Type"); !strings.Contains(contentType, "application/pdf") {
		t.Fatalf("content type = %q, want application/pdf", contentType)
	}

	if contentDisposition := response.Header.Get("Content-Disposition"); !strings.Contains(contentDisposition, "attachment") || !strings.Contains(contentDisposition, ".pdf") {
		t.Fatalf("content disposition = %q, want attachment pdf filename", contentDisposition)
	}

	if !bytes.HasPrefix(recorder.Body.Bytes(), []byte("%PDF")) {
		t.Fatal("expected handler response body to contain a PDF document")
	}
}