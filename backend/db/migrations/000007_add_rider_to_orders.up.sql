ALTER TABLE orders
ADD COLUMN rider_id UUID REFERENCES riders(id) ON DELETE SET NULL;

CREATE INDEX idx_orders_rider_id
ON orders(rider_id);
