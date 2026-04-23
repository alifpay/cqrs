CREATE TABLE customers (
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP,
    id BIGINT PRIMARY KEY,
    status SMALLINT DEFAULT 1,
    full_name TEXT NOT NULL,
    phone TEXT NOT NULL,
    email TEXT,
    info JSONB -- дополнительная информация
) WITH (
    tsdb.hypertable,
    tsdb.partition_column = 'id',
    tsdb.segmentby        = 'phone',
    tsdb.orderby          = 'id DESC'
);

CREATE TABLE docs (
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP,
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    customer_id BIGINT NOT NULL,
    status SMALLINT DEFAULT 1,
    file_type SMALLINT NOT NULL,
    file_path TEXT NOT NULL,
    parsed JSONB -- parsed information from doc
) WITH (
    tsdb.hypertable,
    tsdb.partition_column = 'id',
    tsdb.segmentby        = 'customer_id',
    tsdb.orderby          = 'id DESC'
);
