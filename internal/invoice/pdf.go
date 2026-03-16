package invoice

import (
	"fmt"
	"io"
	"strings"

	"github.com/go-pdf/fpdf"
)

const (
	pdfMargin      = 15.0
	pdfContentWide = 180.0
	pdfLineHeight  = 5.5
	pdfPageLimit   = 272.0
)

type pdfColumn struct {
	Label string
	Width float64
	Align string
}

var pdfColumns = []pdfColumn{
	{Label: "S/N", Width: 10, Align: "C"},
	{Label: "Description", Width: 70, Align: "L"},
	{Label: "Unit", Width: 20, Align: "L"},
	{Label: "Qty", Width: 20, Align: "R"},
	{Label: "Unit Price", Width: 30, Align: "R"},
	{Label: "Total", Width: 30, Align: "R"},
}

func WritePDF(w io.Writer, inv Invoice) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(pdfMargin, pdfMargin, pdfMargin)
	pdf.SetAutoPageBreak(true, pdfMargin)
	pdf.SetTitle(inv.Number, false)
	pdf.SetAuthor(strings.TrimSpace(inv.Seller.Name), false)
	pdf.AddPage()

	drawPDFHeader(pdf, inv)
	drawPDFPartyBlocks(pdf, inv)
	pdf.Ln(8)
	drawPDFItemTable(pdf, inv)
	pdf.Ln(8)
	drawPDFNotes(pdf, inv)
	drawPDFTotals(pdf, inv)
	pdf.Ln(10)
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(90, 108, 143)
	pdf.CellFormat(0, 6, "Thank you for your business.", "", 1, "C", false, 0, "")

	return pdf.Output(w)
}

func drawPDFHeader(pdf *fpdf.Fpdf, inv Invoice) {
	pdf.SetTextColor(16, 32, 58)
	pdf.SetFont("Helvetica", "B", 24)
	pdf.CellFormat(0, 12, "INVOICE", "", 1, "L", false, 0, "")

	pdf.SetFont("Helvetica", "B", 14)
	pdf.CellFormat(0, 8, inv.Number, "", 1, "L", false, 0, "")

	pdf.SetTextColor(90, 108, 143)
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 6, fmt.Sprintf("Issue date: %s", FormatDate(inv.IssueDate)), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 6, fmt.Sprintf("Due date: %s", FormatDate(inv.DueDate)), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 6, fmt.Sprintf("Currency: %s", inv.Currency), "", 1, "L", false, 0, "")

	pdf.SetTextColor(16, 32, 58)
	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(0, 8, fmt.Sprintf("Total due: %s", FormatMoney(inv.Currency, inv.GrandTotal)), "", 1, "L", false, 0, "")
	pdf.Ln(2)

	pdf.SetDrawColor(220, 225, 235)
	pdf.Line(pdfMargin, pdf.GetY(), pdfMargin+pdfContentWide, pdf.GetY())
	pdf.Ln(6)
}

func drawPDFPartyBlocks(pdf *fpdf.Fpdf, inv Invoice) {
	startY := pdf.GetY()
	gap := 6.0
	columnWidth := (pdfContentWide - gap) / 2

	leftHeight := drawPDFInfoBlock(pdf, pdfMargin, startY, columnWidth, "From", partyLines(inv.Seller))
	rightHeight := drawPDFInfoBlock(pdf, pdfMargin+columnWidth+gap, startY, columnWidth, "Bill to", partyLines(inv.Customer))

	pdf.SetY(startY + maxFloat(leftHeight, rightHeight))
}

func drawPDFInfoBlock(pdf *fpdf.Fpdf, x, y, width float64, title string, lines []string) float64 {
	if len(lines) == 0 {
		lines = []string{"Not provided"}
	}

	pdf.SetFont("Helvetica", "", 10)
	wrappedLines := make([]string, 0, len(lines))
	for _, line := range lines {
		wrappedLines = append(wrappedLines, wrapPDFText(pdf, line, width-8)...)
	}
	if len(wrappedLines) == 0 {
		wrappedLines = []string{"Not provided"}
	}

	height := 14.0 + float64(len(wrappedLines))*pdfLineHeight
	pdf.SetFillColor(245, 248, 255)
	pdf.SetDrawColor(220, 225, 235)
	pdf.Rect(x, y, width, height, "DF")

	pdf.SetXY(x+4, y+4)
	pdf.SetTextColor(16, 32, 58)
	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(width-8, 6, title, "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)

	for _, line := range wrappedLines {
		pdf.SetX(x + 4)
		pdf.CellFormat(width-8, pdfLineHeight, line, "", 1, "L", false, 0, "")
	}

	return height
}

func drawPDFItemTable(pdf *fpdf.Fpdf, inv Invoice) {
	drawPDFTableHeader(pdf)
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(16, 32, 58)

	for _, item := range inv.Items {
		descriptionLines := wrapPDFText(pdf, item.Description, pdfColumns[1].Width-4)
		if len(descriptionLines) == 0 {
			descriptionLines = []string{"—"}
		}

		rowHeight := pdfLineHeight * float64(len(descriptionLines))
		if rowHeight < 8 {
			rowHeight = 8
		}

		if pdf.GetY()+rowHeight > pdfPageLimit {
			pdf.AddPage()
			drawPDFTableHeader(pdf)
			pdf.SetFont("Helvetica", "", 10)
			pdf.SetTextColor(16, 32, 58)
		}

		startY := pdf.GetY()
		pdf.CellFormat(pdfColumns[0].Width, rowHeight, fmt.Sprintf("%d", item.Serial), "1", 0, pdfColumns[0].Align, false, 0, "")

		descriptionX := pdf.GetX()
		pdf.MultiCell(pdfColumns[1].Width, pdfLineHeight, strings.Join(descriptionLines, "\n"), "1", "L", false)
		pdf.SetXY(descriptionX+pdfColumns[1].Width, startY)

		pdf.CellFormat(pdfColumns[2].Width, rowHeight, item.Unit, "1", 0, pdfColumns[2].Align, false, 0, "")
		pdf.CellFormat(pdfColumns[3].Width, rowHeight, fmt.Sprintf("%.2f", item.Quantity), "1", 0, pdfColumns[3].Align, false, 0, "")
		pdf.CellFormat(pdfColumns[4].Width, rowHeight, FormatMoney(inv.Currency, item.UnitPrice), "1", 0, pdfColumns[4].Align, false, 0, "")
		pdf.CellFormat(pdfColumns[5].Width, rowHeight, FormatMoney(inv.Currency, item.Total), "1", 0, pdfColumns[5].Align, false, 0, "")
		pdf.Ln(rowHeight)
	}
}

func drawPDFTableHeader(pdf *fpdf.Fpdf) {
	pdf.SetFillColor(245, 248, 255)
	pdf.SetTextColor(90, 108, 143)
	pdf.SetFont("Helvetica", "B", 10)

	for _, column := range pdfColumns {
		pdf.CellFormat(column.Width, 8, column.Label, "1", 0, column.Align, true, 0, "")
	}
	pdf.Ln(8)
}

func drawPDFNotes(pdf *fpdf.Fpdf, inv Invoice) {
	if strings.TrimSpace(inv.Notes) == "" {
		return
	}

	pdf.SetFont("Helvetica", "B", 12)
	pdf.SetTextColor(16, 32, 58)
	pdf.CellFormat(0, 6, "Notes", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, pdfLineHeight, strings.TrimSpace(inv.Notes), "", "L", false)
	pdf.Ln(4)
}

func drawPDFTotals(pdf *fpdf.Fpdf, inv Invoice) {
	labelWidth := 35.0
	valueWidth := 40.0
	startX := pdfMargin + pdfContentWide - labelWidth - valueWidth

	rows := []struct {
		label string
		value string
		fill  bool
	}{
		{label: "Subtotal", value: FormatMoney(inv.Currency, inv.Subtotal)},
		{label: fmt.Sprintf("Tax (%.2f%%)", inv.TaxRate), value: FormatMoney(inv.Currency, inv.TaxAmount)},
		{label: "Discount", value: FormatMoney(inv.Currency, inv.Discount)},
		{label: "Total due", value: FormatMoney(inv.Currency, inv.GrandTotal), fill: true},
	}

	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(16, 32, 58)
	for _, row := range rows {
		pdf.SetX(startX)
		if row.fill {
			pdf.SetFillColor(245, 248, 255)
			pdf.SetFont("Helvetica", "B", 10)
		} else {
			pdf.SetFont("Helvetica", "", 10)
		}

		pdf.CellFormat(labelWidth, 8, row.label, "1", 0, "L", row.fill, 0, "")
		pdf.CellFormat(valueWidth, 8, row.value, "1", 1, "R", row.fill, 0, "")
	}
}

func partyLines(p Party) []string {
	lines := make([]string, 0, 4)
	if value := strings.TrimSpace(p.Name); value != "" {
		lines = append(lines, value)
	}
	if value := strings.TrimSpace(p.Address); value != "" {
		for _, line := range strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				lines = append(lines, trimmed)
			}
		}
	}
	if value := strings.TrimSpace(p.Email); value != "" {
		lines = append(lines, value)
	}
	if value := strings.TrimSpace(p.Phone); value != "" {
		lines = append(lines, value)
	}

	return lines
}

func wrapPDFText(pdf *fpdf.Fpdf, text string, width float64) []string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return nil
	}

	paragraphs := strings.Split(text, "\n")
	lines := make([]string, 0, len(paragraphs))
	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			lines = append(lines, "")
			continue
		}

		words := strings.Fields(paragraph)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}

		current := words[0]
		for _, word := range words[1:] {
			candidate := current + " " + word
			if pdf.GetStringWidth(candidate) <= width {
				current = candidate
				continue
			}

			lines = append(lines, current)
			current = word
		}

		if pdf.GetStringWidth(current) > width {
			lines = append(lines, splitPDFWord(pdf, current, width)...)
			continue
		}

		lines = append(lines, current)
	}

	return lines
}

func splitPDFWord(pdf *fpdf.Fpdf, word string, width float64) []string {
	if word == "" {
		return nil
	}

	fragments := make([]string, 0, len(word))
	var current strings.Builder
	for _, r := range word {
		candidate := current.String() + string(r)
		if current.Len() > 0 && pdf.GetStringWidth(candidate) > width {
			fragments = append(fragments, current.String())
			current.Reset()
		}
		current.WriteRune(r)
	}

	if current.Len() > 0 {
		fragments = append(fragments, current.String())
	}

	return fragments
}

func maxFloat(left, right float64) float64 {
	if left > right {
		return left
	}

	return right
}