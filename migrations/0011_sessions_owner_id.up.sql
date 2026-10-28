ALTER TABLE sessions ADD COLUMN owner_id bigint REFERENCES users(id);
