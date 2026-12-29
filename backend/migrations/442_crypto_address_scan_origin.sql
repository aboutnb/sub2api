-- next_block moves after every scan. Preserve the immutable lower bound for
-- newly issued addresses. A legacy cursor is not proof of assignment height.
ALTER TABLE crypto_deposit_addresses ADD COLUMN first_block BIGINT CHECK (first_block > 0);
CREATE FUNCTION crypto_capture_first_block() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.first_block := NEW.next_block;
    RETURN NEW;
END;
$$;
CREATE TRIGGER crypto_capture_first_block BEFORE INSERT ON crypto_deposit_addresses
    FOR EACH ROW EXECUTE FUNCTION crypto_capture_first_block();

CREATE INDEX crypto_sweep_gas_hash ON crypto_sweep_jobs(chain,gas_tx_hash)
    WHERE gas_tx_hash <> '';
