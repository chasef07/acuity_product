-- changed_xid is the transaction that last changed a Call or, through the
-- human_calling_*_touch_call triggers, anything a Call owns. A reader holding
-- an earlier pg_snapshot finds every later change with pg_visible_in_snapshot,
-- whatever order the writers commit in. NULL means unchanged since this
-- migration. The default is set apart from the column so no row is rewritten.
SET LOCAL lock_timeout = '1s';

ALTER TABLE human_calling_calls ADD COLUMN changed_xid xid8;

ALTER TABLE human_calling_calls ALTER COLUMN changed_xid SET DEFAULT pg_current_xact_id();

CREATE OR REPLACE FUNCTION human_calling_advance_call_version() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
    NEW.changed_xid := pg_current_xact_id();
    NEW.version := OLD.version;
    IF NOT EXISTS (
        SELECT 1 FROM human_calling_calls
        WHERE id = OLD.id AND xmin = pg_current_xact_id()::xid
    ) THEN
        NEW.version := OLD.version + 1;
    END IF;
    RETURN NEW;
END;
$$;
