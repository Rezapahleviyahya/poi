DROP TRIGGER IF EXISTS update_pois_updated_at ON pois;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS pois;
-- Note: extension postgis is intentionally retained or can be dropped if required
