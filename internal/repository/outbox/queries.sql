-- NextBatch
SELECT id, spicedb_batch::bigint AS batch_id
FROM outbox_messages
WHERE spicedb_batch IS NOT NULL AND spicedb_delivered_at IS NULL
ORDER BY id LIMIT 1 FOR UPDATE;

-- BatchMessages
SELECT id, event_type, payload FROM outbox_messages
WHERE spicedb_batch = $1::bigint /* BatchID */ AND spicedb_delivered_at IS NULL
ORDER BY id;

-- MarkDelivered
UPDATE outbox_messages SET spicedb_delivered_at = clock_timestamp()
WHERE spicedb_batch = $1::bigint /* BatchID */ AND spicedb_delivered_at IS NULL;
