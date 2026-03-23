-- +goose Up
-- +goose StatementBegin
CREATE TABLE positions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_order UUID NOT NULL,
    title VARCHAR(500) NOT NULL,
    costs DECIMAL(15, 2) NOT NULL CHECK (costs >= 0),
    valute currency NOT NULL DEFAULT 'USD',
    id_product BIGINT NOT NULL,
    link TEXT NOT NULL,
    preview_link TEXT,
    
    CONSTRAINT fk_positions_order FOREIGN KEY (id_order) 
        REFERENCES orders(id) 
        ON DELETE CASCADE 
        ON UPDATE CASCADE,
    
    CHECK (LENGTH(title) >= 1 AND LENGTH(title) <= 500),
    CHECK (id_product > 0)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE positions;
-- +goose StatementEnd
