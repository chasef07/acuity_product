SET LOCAL lock_timeout = '1s';

-- The worker polls slowly once every queue has been quiet for a while. Each
-- enqueue notifies it so the next poll happens at once. The notification
-- carries nothing: the queues stay the source of truth, and a missed
-- notification only delays work until the worker's fallback poll.
CREATE FUNCTION worker_wake() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
    PERFORM pg_notify('acuity_worker_wake', '');
    RETURN NULL;
END;
$$;

CREATE TRIGGER human_calling_provider_receipts_wake_worker
AFTER INSERT ON human_calling_provider_receipts
FOR EACH ROW EXECUTE FUNCTION worker_wake();

CREATE TRIGGER human_calling_provider_commands_wake_worker
AFTER INSERT ON human_calling_provider_commands
FOR EACH ROW EXECUTE FUNCTION worker_wake();

CREATE TRIGGER messaging_provider_receipts_wake_worker
AFTER INSERT ON messaging_provider_receipts
FOR EACH ROW EXECUTE FUNCTION worker_wake();

CREATE TRIGGER messaging_provider_commands_wake_worker
AFTER INSERT ON messaging_provider_commands
FOR EACH ROW EXECUTE FUNCTION worker_wake();

CREATE TRIGGER messaging_attachments_wake_worker
AFTER INSERT ON messaging_attachments
FOR EACH ROW EXECUTE FUNCTION worker_wake();

CREATE TRIGGER ai_interaction_receipts_wake_worker
AFTER INSERT ON ai_interaction_receipts
FOR EACH ROW EXECUTE FUNCTION worker_wake();

CREATE TRIGGER work_task_acknowledgements_wake_worker
AFTER INSERT ON work_task_acknowledgements
FOR EACH ROW EXECUTE FUNCTION worker_wake();
