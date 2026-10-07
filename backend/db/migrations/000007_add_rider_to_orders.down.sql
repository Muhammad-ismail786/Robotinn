DROP INDEX IF EXISTS idx_orders_rider_id;

ALTER TABLE orders
DROP COLUMN IF EXISTS rider_id;
