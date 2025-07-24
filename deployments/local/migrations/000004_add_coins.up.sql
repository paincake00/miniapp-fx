ALTER TABLE player ADD COLUMN coin BIGINT DEFAULT 0;
ALTER TABLE player ADD CONSTRAINT chk_coins_non_negative CHECK (coin >= 0);