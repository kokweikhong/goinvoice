# GoInvoice

GoInvoice is a lightweight Go web app for generating printable invoices.

## Features

- Create invoices with S/N, description, unit, quantity, unit price, and line totals
- Automatic subtotal, tax, discount, and grand total calculation
- Seller and customer sections
- Clean print-friendly invoice preview
- Download the generated invoice as a PDF file
- Uses a lightweight Go PDF library for invoice export

## Run locally

1. Start the app:

   go run .

2. Open your browser at `http://localhost:8080`

## Test

Run:

go test ./...

## Project structure

- `main.go` - HTTP server and route handlers
- `internal/invoice` - invoice parsing and calculation logic
- `templates` - HTML templates
- `static` - CSS and browser-side JavaScript

## Notes

- Use the preview page Download invoice button for a PDF file.
- Use the browser print dialog if you want a printed copy or browser-based Save as PDF.
- Set the `PORT` environment variable if you want to run on a different port.
