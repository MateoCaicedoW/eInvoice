package services

import (
	"encoding/base64"

	qrcode "github.com/skip2/go-qrcode"
)

type QRService interface {
	GenerateBase64(cufe string) (string, error)
}

type qrService struct{}

func NewQRService() QRService {
	return &qrService{}
}

func (s *qrService) GenerateBase64(cufe string) (string, error) {
	qr, err := qrcode.Encode(cufe, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(qr), nil
}
