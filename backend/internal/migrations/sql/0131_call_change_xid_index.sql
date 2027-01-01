-- acuity:no-transaction
-- acuity:complete-if-true
SELECT EXISTS (
    SELECT 1 FROM pg_index
    WHERE indexrelid = to_regclass('public.human_calling_calls_changed_xid_idx')
        AND indisvalid AND indisready
);

-- acuity:next-statement
SET lock_timeout = '15s';

-- acuity:next-statement
DROP INDEX CONCURRENTLY IF EXISTS human_calling_calls_changed_xid_idx;

-- acuity:next-statement
CREATE INDEX CONCURRENTLY human_calling_calls_changed_xid_idx
    ON human_calling_calls (changed_xid)
    WHERE changed_xid IS NOT NULL;

-- acuity:next-statement
RESET lock_timeout;
