CREATE TABLE IF NOT EXISTS invoices (
    id TEXT PRIMARY KEY,
    number TEXT NOT NULL,
    prefix TEXT DEFAULT '',
    issue_date TEXT NOT NULL,
    document_type TEXT DEFAULT '01',

    issuer_nit TEXT NOT NULL,
    issuer_dv TEXT NOT NULL,
    issuer_business_name TEXT NOT NULL,
    issuer_address TEXT DEFAULT '',
    issuer_phone TEXT DEFAULT '',
    issuer_email TEXT DEFAULT '',

    receiver_nit TEXT NOT NULL,
    receiver_dv TEXT NOT NULL,
    receiver_business_name TEXT NOT NULL,
    receiver_address TEXT DEFAULT '',
    receiver_phone TEXT DEFAULT '',
    receiver_email TEXT DEFAULT '',

    subtotal REAL NOT NULL,
    tax REAL NOT NULL DEFAULT 0,
    total REAL NOT NULL,

    items_json TEXT DEFAULT '[]',
    cufe TEXT DEFAULT '',
    xml_content TEXT DEFAULT '',
    created_at TEXT NOT NULL
);
