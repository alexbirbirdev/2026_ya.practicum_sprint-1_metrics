CREATE TABLE metrics (
    name text NOT NULL,
    type text NOT NULL,
    delta bigint,
    value double precision,
    PRIMARY KEY (name, type),
    CHECK (
        (type = 'counter' AND delta IS NOT NULL AND value IS NULL)
        OR (type = 'gauge' AND delta IS NULL AND value IS NOT NULL)
    )
);
