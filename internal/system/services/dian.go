package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"factura-electronica/internal/system/models"
)

type DIANService interface {
	GenerateCUFE(input models.InvoiceInput) string
	GenerateXML(input models.InvoiceInput, cufe string) (string, error)
}

type dianService struct{}

func NewDIANService() DIANService {
	return &dianService{}
}

type InvoiceXML struct {
	XMLName              xml.Name        `xml:"urn:oasis:names:specification:ubl:schema:xsd:Invoice-2 Invoice"`
	UBLVersionID         string          `xml:"cbc:UBLVersionID"`
	CustomizationID      string          `xml:"cbc:CustomizationID"`
	ProfileID            string          `xml:"cbc:ProfileID"`
	ID                   string          `xml:"cbc:ID"`
	UUID                 string          `xml:"cbc:UUID"`
	IssueDate            string          `xml:"cbc:IssueDate"`
	IssueTime            string          `xml:"cbc:IssueTime"`
	InvoiceTypeCode      string          `xml:"cbc:InvoiceTypeCode"`
	Notes                string          `xml:"cbc:Notes"`
	AccountingSupplier   AccountingParty `xml:"cac:AccountingSupplierParty"`
	AccountingCustomer   AccountingParty `xml:"cac:AccountingCustomerParty"`
	TaxTotal             TaxTotal        `xml:"cac:TaxTotal"`
	LegalMonetaryTotal   MonetaryTotal   `xml:"cac:LegalMonetaryTotal"`
	InvoiceLines         []InvoiceLine   `xml:"cac:InvoiceLine"`
}

type AccountingParty struct {
	Party Party `xml:"cac:Party"`
}

type Party struct {
	PartyTaxScheme   PartyTaxScheme   `xml:"cac:PartyTaxScheme"`
	PartyLegalEntity PartyLegalEntity `xml:"cac:PartyLegalEntity"`
	Contact          Contact          `xml:"cac:Contact"`
}

type PartyTaxScheme struct {
	TaxScheme TaxScheme `xml:"cac:TaxScheme"`
}

type TaxScheme struct {
	ID string `xml:"cbc:ID"`
}

type PartyLegalEntity struct {
	RegistrationName string `xml:"cbc:RegistrationName"`
	CompanyID        string `xml:"cbc:CompanyID"`
}

type Contact struct {
	Telephone      string `xml:"cbc:Telephone"`
	ElectronicMail string `xml:"cbc:ElectronicMail"`
}

type TaxTotal struct {
	TaxAmount    string        `xml:"cbc:TaxAmount"`
	TaxSubtotals []TaxSubtotal `xml:"cac:TaxSubtotal"`
}

type TaxSubtotal struct {
	TaxableAmount string      `xml:"cbc:TaxableAmount"`
	TaxAmount     string      `xml:"cbc:TaxAmount"`
	TaxCategory   TaxCategory `xml:"cac:TaxCategory"`
}

type TaxCategory struct {
	ID        string    `xml:"cbc:ID"`
	Percent   string    `xml:"cbc:Percent"`
	TaxScheme TaxScheme `xml:"cac:TaxScheme"`
}

type MonetaryTotal struct {
	LineExtensionAmount string `xml:"cbc:LineExtensionAmount"`
	TaxInclusiveAmount  string `xml:"cbc:TaxInclusiveAmount"`
	PayableAmount       string `xml:"cbc:PayableAmount"`
}

type InvoiceLine struct {
	ID                  string `xml:"cbc:ID"`
	InvoicedQuantity    string `xml:"cbc:InvoicedQuantity"`
	LineExtensionAmount string `xml:"cbc:LineExtensionAmount"`
	Item                Item   `xml:"cac:Item"`
	Price               Price  `xml:"cac:Price"`
}

type Item struct {
	Description string `xml:"cbc:Description"`
}

type Price struct {
	PriceAmount string `xml:"cbc:PriceAmount"`
}

func (s *dianService) GenerateCUFE(input models.InvoiceInput) string {
	data := strings.Join([]string{
		input.IssuerNIT,
		input.IssuerDV,
		input.DocumentType,
		input.Prefix,
		input.Number,
		input.ReceiverNIT,
		input.ReceiverDV,
		input.IssueDate,
		"COP",
		fmt.Sprintf("%.2f", input.Total),
	}, "")

	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (s *dianService) GenerateXML(input models.InvoiceInput, cufe string) (string, error) {
	t, err := time.Parse(time.RFC3339, input.IssueDate)
	if err != nil {
		t = time.Now()
	}

	invoice := InvoiceXML{
		UBLVersionID:    "2.1",
		CustomizationID: "10",
		ProfileID:       "DIAN 2.1",
		ID:              input.Prefix + input.Number,
		UUID:            cufe,
		IssueDate:       t.Format("2006-01-02"),
		IssueTime:       t.Format("15:04:05"),
		InvoiceTypeCode: input.DocumentType,
		Notes:           fmt.Sprintf("CUFE: %s", cufe),
		AccountingSupplier: AccountingParty{
			Party: Party{
				PartyTaxScheme: PartyTaxScheme{TaxScheme: TaxScheme{ID: "01"}},
				PartyLegalEntity: PartyLegalEntity{
					RegistrationName: input.IssuerBusinessName,
					CompanyID:        input.IssuerNIT + "-" + input.IssuerDV,
				},
				Contact: Contact{
					Telephone:      input.IssuerPhone,
					ElectronicMail: input.IssuerEmail,
				},
			},
		},
		AccountingCustomer: AccountingParty{
			Party: Party{
				PartyTaxScheme: PartyTaxScheme{TaxScheme: TaxScheme{ID: "01"}},
				PartyLegalEntity: PartyLegalEntity{
					RegistrationName: input.ReceiverBusinessName,
					CompanyID:        input.ReceiverNIT + "-" + input.ReceiverDV,
				},
				Contact: Contact{
					Telephone:      input.ReceiverPhone,
					ElectronicMail: input.ReceiverEmail,
				},
			},
		},
		TaxTotal: TaxTotal{
			TaxAmount: fmt.Sprintf("%.2f", input.Tax),
			TaxSubtotals: []TaxSubtotal{
				{
					TaxableAmount: fmt.Sprintf("%.2f", input.Subtotal),
					TaxAmount:     fmt.Sprintf("%.2f", input.Tax),
					TaxCategory: TaxCategory{
						ID:      "01",
						Percent: "19.00",
						TaxScheme: TaxScheme{ID: "01"},
					},
				},
			},
		},
		LegalMonetaryTotal: MonetaryTotal{
			LineExtensionAmount: fmt.Sprintf("%.2f", input.Subtotal),
			TaxInclusiveAmount:  fmt.Sprintf("%.2f", input.Total),
			PayableAmount:       fmt.Sprintf("%.2f", input.Total),
		},
	}

	for i, item := range input.Items {
		invoice.InvoiceLines = append(invoice.InvoiceLines, InvoiceLine{
			ID:                  fmt.Sprintf("%d", i+1),
			InvoicedQuantity:    fmt.Sprintf("%d", item.Quantity),
			LineExtensionAmount: fmt.Sprintf("%.2f", item.UnitValue*float64(item.Quantity)),
			Item:                Item{Description: item.Description},
			Price:               Price{PriceAmount: fmt.Sprintf("%.2f", item.UnitValue)},
		})
	}

	output, err := xml.MarshalIndent(invoice, "", "  ")
	if err != nil {
		return "", err
	}

	return xml.Header + string(output), nil
}
