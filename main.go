package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/kokweikhong/goinvoice/internal/invoice"
)

//go:embed templates/*.html static/*
var assets embed.FS

type application struct {
	templates *template.Template
	static    http.Handler
}

type indexViewData struct {
	InvoiceNumber string
	Today         string
	DueDate       string
	Currency      string
	TaxRate       string
	Discount      string
}

type previewViewData struct {
	Invoice invoice.Invoice
}

func main() {
	app, err := newApplication()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", app.static))
	mux.HandleFunc("/invoice/download", app.handleInvoiceDownload)
	mux.HandleFunc("/invoice", app.handleInvoice)
	mux.HandleFunc("/", app.handleIndex)

	address := ":" + envOrDefault("PORT", "8080")
	log.Printf("GoInvoice running at http://localhost%s", address)

	if err := http.ListenAndServe(address, app.logRequests(mux)); err != nil {
		log.Fatal(err)
	}
}

func newApplication() (*application, error) {
	funcMap := template.FuncMap{
		"money":       invoice.FormatMoney,
		"displayDate": invoice.FormatDate,
	}

	templates, err := template.New("").Funcs(funcMap).ParseFS(assets, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	staticFS, err := fs.Sub(assets, "static")
	if err != nil {
		return nil, fmt.Errorf("load static files: %w", err)
	}

	return &application{
		templates: templates,
		static:    http.FileServer(http.FS(staticFS)),
	}, nil
}

func (app *application) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	now := time.Now()
	data := indexViewData{
		InvoiceNumber: fmt.Sprintf("INV-%s", now.Format("20060102-150405")),
		Today:         now.Format("2006-01-02"),
		DueDate:       now.AddDate(0, 0, 7).Format("2006-01-02"),
		Currency:      "USD",
		TaxRate:       "0",
		Discount:      "0",
	}

	app.render(w, http.StatusOK, "index.html", data)
}

func (app *application) handleInvoice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	generatedInvoice, err := invoiceFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	app.render(w, http.StatusOK, "preview.html", previewViewData{Invoice: generatedInvoice})
}

func (app *application) handleInvoiceDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	generatedInvoice, err := invoiceFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var buffer bytes.Buffer
	if err := invoice.WritePDF(&buffer, generatedInvoice); err != nil {
		log.Printf("render invoice pdf: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	filename := sanitizeFilename(generatedInvoice.Number)
	if filename == "" {
		filename = "invoice"
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename+".pdf"))
	w.WriteHeader(http.StatusOK)
	_, _ = buffer.WriteTo(w)
}

func (app *application) render(w http.ResponseWriter, status int, name string, data any) {
	var buffer bytes.Buffer

	if err := app.templates.ExecuteTemplate(&buffer, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buffer.WriteTo(w)
}

func invoiceFromRequest(r *http.Request) (invoice.Invoice, error) {
	if err := r.ParseForm(); err != nil {
		return invoice.Invoice{}, fmt.Errorf("unable to read submitted form")
	}

	return invoice.BuildFromValues(r.PostForm)
}

func (app *application) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}

	return fallback
}

func sanitizeFilename(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	var builder strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			builder.WriteRune(r)
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
		case r == '-' || r == '_':
			builder.WriteRune(r)
		default:
			builder.WriteRune('_')
		}
	}

	return strings.Trim(builder.String(), "_")
}