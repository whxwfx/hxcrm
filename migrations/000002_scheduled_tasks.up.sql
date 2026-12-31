CREATE TABLE IF NOT EXISTS scheduled_tasks (
    name            varchar(128) PRIMARY KEY,
    description     varchar(512),
    schedule        varchar(128) NOT NULL,
    with_seconds    boolean      NOT NULL DEFAULT false,
    executor_type   varchar(32)  NOT NULL DEFAULT 'method',
    executor_config text,
    task_group      varchar(64),
    retry           bigint       NOT NULL DEFAULT 0,
    timeout_sec     bigint       NOT NULL DEFAULT 0,
    policy          bigint       NOT NULL DEFAULT 0,
    enabled         boolean      NOT NULL,
    last_claim_at   timestamptz,
    claim_owner     uuid,
    claim_until     timestamptz,
    created_at      timestamptz,
    updated_at      timestamptz
);
