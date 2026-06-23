CREATE TABLE queue_items (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_id  bigint NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    guest_id    bigint REFERENCES guests (id) ON DELETE SET NULL,
    position    integer NOT NULL,
    video_id    text NOT NULL,
    title       text NOT NULL DEFAULT '',
    artist      text NOT NULL DEFAULT '',
    artwork_url text NOT NULL DEFAULT '',
    singer_name text NOT NULL DEFAULT '',
    status      text NOT NULL DEFAULT 'queued',
    score       integer,
    sung_at     timestamptz
);

CREATE INDEX idx_queue_items_cursor ON queue_items (session_id, position, id);
CREATE INDEX idx_queue_items_guest ON queue_items (guest_id, status);
