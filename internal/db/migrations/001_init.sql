-- Create "event" table
CREATE TABLE IF NOT EXISTS event (
    id BLOB PRIMARY KEY,
    token TEXT NOT NULL,
    price INT NOT NULL
);

-- Create "player" table
CREATE TABLE IF NOT EXISTS player (
    id BLOB PRIMARY KEY,
    event BLOB NOT NULL,
    name TEXT NOT NULL,
    tg INT NOT NULL,
    present TEXT NOT NULL,
    FOREIGN KEY(event) REFERENCES event(id)
);
