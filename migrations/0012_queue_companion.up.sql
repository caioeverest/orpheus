ALTER TABLE queue_items
    ADD COLUMN companion_guest_ids bigint[] NOT NULL DEFAULT '{}';
