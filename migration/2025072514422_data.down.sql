-- Rollback script: Drop all tables in reverse order
DROP TABLE IF EXISTS order_items CASCADE;
DROP TABLE IF EXISTS orders CASCADE;
DROP TABLE IF EXISTS products CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS accounts CASCADE;
DROP TABLE IF EXISTS roles CASCADE;

-- Drop UUID extension (optional, only if no other tables use it)
-- DROP EXTENSION IF EXISTS "uuid-ossp";