-- +goose Up
-- Старые события и изменения шаблонов остаются вне очереди SpiceDB.
ALTER TABLE outbox_messages
    ADD COLUMN spicedb_batch bigint,
    ADD COLUMN spicedb_delivered_at timestamptz;

-- Обработчик выбирает первое неподтверждённое событие и отправляет всю его транзакцию.
CREATE INDEX outbox_spicedb_pending ON outbox_messages (id)
    WHERE spicedb_batch IS NOT NULL AND spicedb_delivered_at IS NULL;
CREATE INDEX outbox_spicedb_batch ON outbox_messages (spicedb_batch, id)
    WHERE spicedb_batch IS NOT NULL AND spicedb_delivered_at IS NULL;
