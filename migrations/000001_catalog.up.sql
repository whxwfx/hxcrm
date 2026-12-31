CREATE TABLE IF NOT EXISTS catalog_entries (
    id         varchar(64)  PRIMARY KEY,
    title      varchar(256) NOT NULL,
    published  boolean      NOT NULL DEFAULT false
);

INSERT INTO catalog_entries (id, title, published)
VALUES ('entry-1', '示例目录条目', true)
ON CONFLICT (id) DO NOTHING;
