-- Rename the column and index to preserve data
ALTER TABLE `IdempotencyKey` RENAME COLUMN `key` TO `idemKey`;
ALTER TABLE `IdempotencyKey` RENAME INDEX `IdempotencyKey_key_key` TO `IdempotencyKey_idemKey_key`;
