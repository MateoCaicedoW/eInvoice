# Factura Electrónica

Sistema de facturación electrónica colombiana compatible con DIAN. Genera facturas electrónicas con CUFE, XML (UBL 2.1) y PDF.

## Stack

- **Go 1.25** — backend
- **LeapKit** — router, middleware, sesiones
- **SQLite** — base de datos
- **Gomponents** — renderizado HTML (web UI)
- **HTMX + Tailwind CSS** — frontend
- **DIAN UBL 2.1** — formato de factura electrónica

## Estructura

```
internal/
├── api/
│   ├── invoices/        → handlers JSON API
│   └── routes.go        → registro rutas API
├── web/
│   ├── invoices/        → handlers web (HTML)
│   └── routes.go        → registro rutas web
├── system/
│   ├── json/            → helper Write/Error para respuestas JSON
│   ├── models/          → structs de datos (Invoice, InvoiceInput)
│   └── services/        → interfaces + implementaciones inyectadas via context
│       ├── invoice.go   → InvoiceService (CRUD)
│       ├── dian.go      → DIANService (CUFE, XML)
│       ├── pdf.go       → PDFService (generación PDF)
│       └── qr.go        → QRService (código QR)
└── app.go               → punto de entrada, crea servicios y registra rutas
```

## Endpoints

### Web UI

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/` | Redirige a /invoices |
| GET | `/invoices` | Lista de facturas |
| GET | `/invoices/new` | Formulario nueva factura |
| POST | `/invoices` | Crear factura (form) |
| GET | `/invoices/{id}` | Detalle de factura |
| GET | `/invoices/{id}/xml` | Descargar XML |
| GET | `/invoices/{id}/pdf` | Descargar PDF |

### JSON API

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/api/invoices` | Lista todas las facturas |
| POST | `/api/invoices` | Crear factura (JSON) |
| GET | `/api/invoices/{id}` | Obtener factura por ID |

### Ejemplo POST /api/invoices

```json
{
  "number": "1",
  "prefix": "FAC",
  "issue_date": "2026-06-29T10:00:00",
  "issuer_nit": "123456789",
  "issuer_dv": "0",
  "issuer_business_name": "Mi Empresa SAS",
  "issuer_address": "Calle 123 #45-67",
  "issuer_phone": "3001234567",
  "issuer_email": "empresa@ejemplo.com",
  "receiver_nit": "987654321",
  "receiver_dv": "1",
  "receiver_business_name": "Cliente SAS",
  "receiver_address": "Av 987 #12-34",
  "receiver_phone": "3109876543",
  "receiver_email": "cliente@ejemplo.com",
  "subtotal": 100000,
  "tax": 19000,
  "total": 119000,
  "items": [
    {
      "description": "Producto 1",
      "quantity": 2,
      "unit_value": 50000
    }
  ]
}
```

## Getting Started

```sh
go mod download
go tool dev
```

Acceder en http://localhost:3000.

## Build

```sh
go tool tailo -i internal/system/assets/tailwind.css -o internal/system/assets/application.css
go build -o bin/app ./cmd/app
```
