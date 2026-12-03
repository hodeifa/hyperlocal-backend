-- Tambahkan constraint untuk format nomor HP
-- Jalankan dulu di psql untuk cek data kotor:
-- SELECT id, phone_number FROM customers WHERE phone_number !~ '^628[1-9][0-9]{7,10}$';

ALTER TABLE customers
  ADD CONSTRAINT chk_customers_phone_format
  CHECK (phone_number ~ '^628[1-9][0-9]{7,10}$');

ALTER TABLE drivers
  ADD CONSTRAINT chk_drivers_phone_format
  CHECK (phone_number ~ '^628[1-9][0-9]{7,10}$');