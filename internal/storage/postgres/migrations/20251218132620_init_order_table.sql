-- +goose Up
-- +goose StatementBegin
CREATE TYPE order_status AS ENUM ('created','check', 'rejected', 'approved');

CREATE TYPE currency AS ENUM ('USD','RUB');

CREATE TABLE IF NOT EXISTS orders (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  sum DECIMAL(15, 2) NOT NULL CHECK (sum >= 0),
  status order_status NOT NULL DEFAULT 'created',
  date_of_order TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  valute currency NOT NULL DEFAULT 'RUB',
  id_panel BIGINT NOT NULL,
  id_user UUID NOT NULL,
  id_bill BIGINT NOT NULL,
  id_panel_owner UUID NOT NULL,         
  CHECK (id_panel > 0),
  CHECK (id_bill > 0)
  );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS orders;
DROP TYPE IF EXISTS order_status;
DROP TYPE IF EXISTS currency;
-- +goose StatementEnd
