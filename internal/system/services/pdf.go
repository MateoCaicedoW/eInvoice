package services

import (
	"bytes"
	"fmt"

	"factura-electronica/internal/system/models"

	"github.com/go-pdf/fpdf"
)

type PDFService interface {
	Generate(input models.InvoiceInput, cufe string) ([]byte, error)
}

type pdfService struct{}

func NewPDFService() PDFService {
	return &pdfService{}
}

func (s *pdfService) Generate(input models.InvoiceInput, cufe string) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "Letter", "")
	pdf.SetMargins(20, 20, 20)
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 18)
	pdf.Cell(0, 12, "FACTURA ELECTRONICA")
	pdf.Ln(16)

	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, fmt.Sprintf("Numero: %s%s", input.Prefix, input.Number))
	pdf.Ln(6)
	pdf.Cell(0, 5, fmt.Sprintf("Fecha: %s", input.IssueDate))
	pdf.Ln(6)
	pdf.Cell(0, 5, fmt.Sprintf("CUFE: %s", cufe))
	pdf.Ln(10)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.Cell(0, 7, "EMISOR")
	pdf.Ln(8)
	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, fmt.Sprintf("Razon Social: %s", input.IssuerBusinessName))
	pdf.Ln(5)
	pdf.Cell(0, 5, fmt.Sprintf("NIT: %s-%s", input.IssuerNIT, input.IssuerDV))
	pdf.Ln(5)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.Cell(0, 7, "ADQUIRIENTE")
	pdf.Ln(8)
	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, fmt.Sprintf("Razon Social: %s", input.ReceiverBusinessName))
	pdf.Ln(5)
	pdf.Cell(0, 5, fmt.Sprintf("NIT: %s-%s", input.ReceiverNIT, input.ReceiverDV))
	pdf.Ln(10)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.Cell(0, 7, "DETALLE")
	pdf.Ln(8)

	colW := []float64{10, 70, 20, 30, 30}
	header := []string{"#", "Descripcion", "Cant.", "Vr. Unit", "Total"}
	pdf.SetFont("Helvetica", "B", 9)
	for i, h := range header {
		pdf.CellFormat(colW[i], 6, h, "1", 0, "C", false, 0, "")
	}
	pdf.Ln(-1)

	pdf.SetFont("Helvetica", "", 9)
	for i, item := range input.Items {
		row := []string{
			fmt.Sprintf("%d", i+1),
			item.Description,
			fmt.Sprintf("%d", item.Quantity),
			fmt.Sprintf("$%.2f", item.UnitValue),
			fmt.Sprintf("$%.2f", item.UnitValue*float64(item.Quantity)),
		}
		for j, r := range row {
			pdf.CellFormat(colW[j], 6, r, "1", 0, "C", false, 0, "")
		}
		pdf.Ln(-1)
	}

	pdf.Ln(6)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(0, 7, fmt.Sprintf("Subtotal: $%.2f", input.Subtotal), "", 0, "R", false, 0, "")
	pdf.Ln(7)
	pdf.CellFormat(0, 7, fmt.Sprintf("IVA 19%%: $%.2f", input.Tax), "", 0, "R", false, 0, "")
	pdf.Ln(7)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(0, 8, fmt.Sprintf("TOTAL: $%.2f", input.Total), "", 0, "R", false, 0, "")

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
