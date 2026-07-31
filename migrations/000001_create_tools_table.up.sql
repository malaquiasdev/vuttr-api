CREATE TABLE IF NOT EXISTS tools (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    link TEXT NOT NULL,
    description TEXT NOT NULL,
    tags TEXT[] NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tools_tags ON tools USING GIN (tags);
