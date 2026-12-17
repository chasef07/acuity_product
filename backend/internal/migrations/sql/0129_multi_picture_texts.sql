-- A patient's text can carry several pictures and any amount of writing. Each
-- Message keeps its pictures in the order the patient sent them.
SET LOCAL lock_timeout = '1s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE messaging_attachments
    DROP CONSTRAINT messaging_attachments_message_id_key,
    ADD COLUMN position smallint NOT NULL DEFAULT 0 CHECK (position >= 0),
    ADD CONSTRAINT messaging_attachments_message_position_key UNIQUE (message_id, position);

-- The 1,600 character limit belongs to texts the office sends.
ALTER TABLE messaging_messages
    DROP CONSTRAINT messaging_messages_body_check,
    ADD CONSTRAINT messaging_messages_body_check CHECK (
        body IS NULL
        OR (
            body = btrim(body)
            AND body <> ''
            AND (direction = 'INBOUND' OR char_length(body) <= 1600)
        )
    );

-- Texts with more than one picture were rejected whole. Reprocess the ones
-- whose pictures the provider may still hold. The prior worker runs until the
-- release promotes the new one and would reject them again, so each looks
-- claimed until then.
UPDATE messaging_provider_receipts
SET state = 'PROCESSING',
    processing_started_at = now() + interval '30 minutes',
    projected_at = NULL,
    projection_error_code = NULL
WHERE event_type = 'message.received'
    AND state = 'FAILED'
    AND received_at >= '2026-11-17T00:00:00Z';
