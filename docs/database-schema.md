CREATE TABLE products(
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	code VARCHAR(50) NOT NULL UNIQUE,
	description VARCHAR(255) NOT NULL,
	balance INTEGER NOT NULL CHECK(balance >=0),
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE invoices(
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	number BIGINT NOT NULL UNIQUE,
	status VARCHAR(10) NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'CLOSED')),
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	closed_at TIMESTAMPTZ
);

CREATE SEQUENCE invoice_number_seq START 1;
ALTER TABLE invoices
	ALTER COLUMN number SET DEFAULT nextval('invoice_number_seq');

CREATE TABLE invoice_items(
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	invoice_id BIGINT NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
	product_code VARCHAR(50) NOT NULL,
	quantity INTEGER NOT NULL CHECK (quantity > 0),
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_invoice_items_invoice_id ON invoice_items (invoice_id);
CREATE INDEX idx_invoice_items_product_code ON invoice_items (product_code);