CREATE TABLE settings (
    id bigint PRIMARY KEY,
    gap_seconds integer NOT NULL,
    countdown_seconds integer NOT NULL,
    preload_count integer NOT NULL,
    end_trim_seconds integer NOT NULL,
    display_mode text NOT NULL,
    icon_choice text NOT NULL,
    locale text NOT NULL
);
