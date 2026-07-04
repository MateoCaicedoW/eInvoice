package services

import (
	"database/sql"
	"time"

	"factura-electronica/internal/system/models"

	"github.com/google/uuid"
)

type InvoiceService interface {
	GetAll() ([]models.Invoice, error)
	GetByID(id string) (*models.Invoice, error)
	Create(inv *models.Invoice) error
	Delete(id string) error
}

type invoiceService struct {
	db *sql.DB
}

func NewInvoiceService(db *sql.DB) InvoiceService {
	return &invoiceService{db: db}
}

func (s *invoiceService) GetAll() ([]models.Invoice, error) {
	rows, err := s.db.Query(`SELECT * FROM invoices ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []models.Invoice
	for rows.Next() {
		var inv models.Invoice
		err := rows.Scan(
			&inv.ID, &inv.Number, &inv.Prefix, &inv.IssueDate, &inv.DocumentType,
			&inv.IssuerNIT, &inv.IssuerDV, &inv.IssuerBusinessName, &inv.IssuerAddress, &inv.IssuerPhone, &inv.IssuerEmail,
			&inv.ReceiverNIT, &inv.ReceiverDV, &inv.ReceiverBusinessName, &inv.ReceiverAddress, &inv.ReceiverPhone, &inv.ReceiverEmail,
			&inv.Subtotal, &inv.Tax, &inv.Total,
			&inv.ItemsJSON, &inv.Cufe, &inv.XMLContent, &inv.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		invoices = append(invoices, inv)
	}
	return invoices, nil
}

func (s *invoiceService) GetByID(id string) (*models.Invoice, error) {
	row := s.db.QueryRow(`SELECT * FROM invoices WHERE id = ?`, id)
	var inv models.Invoice
	err := row.Scan(
		&inv.ID, &inv.Number, &inv.Prefix, &inv.IssueDate, &inv.DocumentType,
		&inv.IssuerNIT, &inv.IssuerDV, &inv.IssuerBusinessName, &inv.IssuerAddress, &inv.IssuerPhone, &inv.IssuerEmail,
		&inv.ReceiverNIT, &inv.ReceiverDV, &inv.ReceiverBusinessName, &inv.ReceiverAddress, &inv.ReceiverPhone, &inv.ReceiverEmail,
		&inv.Subtotal, &inv.Tax, &inv.Total,
		&inv.ItemsJSON, &inv.Cufe, &inv.XMLContent, &inv.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (s *invoiceService) Create(inv *models.Invoice) error {
	inv.ID = uuid.New().String()
	inv.CreatedAt = time.Now().UTC().Format(time.RFC3339)

	_, err := s.db.Exec(`
		INSERT INTO invoices (
			id, number, prefix, issue_date, document_type,
			issuer_nit, issuer_dv, issuer_business_name, issuer_address, issuer_phone, issuer_email,
			receiver_nit, receiver_dv, receiver_business_name, receiver_address, receiver_phone, receiver_email,
			subtotal, tax, total,
			items_json, cufe, xml_content, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		inv.ID, inv.Number, inv.Prefix, inv.IssueDate, inv.DocumentType,
		inv.IssuerNIT, inv.IssuerDV, inv.IssuerBusinessName, inv.IssuerAddress, inv.IssuerPhone, inv.IssuerEmail,
		inv.ReceiverNIT, inv.ReceiverDV, inv.ReceiverBusinessName, inv.ReceiverAddress, inv.ReceiverPhone, inv.ReceiverEmail,
		inv.Subtotal, inv.Tax, inv.Total,
		inv.ItemsJSON, inv.Cufe, inv.XMLContent, inv.CreatedAt,
	)
	return err
}

func (s *invoiceService) Delete(id string) error {
	_, err := s.db.Exec(`DELETE FROM invoices WHERE id = ?`, id)
	return err
}
