CREATE TABLE crm_import_sources (
    id uuid PRIMARY KEY, org_id uuid NOT NULL, owner_id uuid NOT NULL, name text NOT NULL, permission text NOT NULL,
    purpose text NOT NULL, mapping jsonb NOT NULL, expires_at timestamptz NOT NULL, created_at timestamptz NOT NULL
);
CREATE TABLE crm_import_batches (
    id uuid PRIMARY KEY, org_id uuid NOT NULL, owner_id uuid NOT NULL, source_id uuid NOT NULL REFERENCES crm_import_sources,
    fingerprint text NOT NULL, collected_at timestamptz NOT NULL, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
    state text NOT NULL CHECK (state IN ('preview','processing','paused','completed','rolled_back')),
    total int NOT NULL CHECK (total BETWEEN 1 AND 20000), processed int NOT NULL CHECK (processed BETWEEN 0 AND total),
    message text NOT NULL, request_id text NOT NULL, run_id uuid, rolled_back_by uuid
);
CREATE INDEX crm_import_org ON crm_import_batches(org_id,created_at);
CREATE INDEX crm_import_fingerprint ON crm_import_batches(source_id,fingerprint);
CREATE INDEX crm_import_queue ON crm_import_batches(updated_at) WHERE state='processing';
CREATE TABLE crm_import_rows (
    batch_id uuid NOT NULL REFERENCES crm_import_batches, row_no int NOT NULL,
    raw jsonb NOT NULL, fingerprint text NOT NULL, plan text NOT NULL, result text NOT NULL, reason text NOT NULL,
    business_id uuid REFERENCES crm_businesses, expected_version bigint NOT NULL, written_version bigint NOT NULL,
    decision text NOT NULL, reviewed_by uuid, review_note text NOT NULL, reviewed_at timestamptz, rollback text NOT NULL,
    PRIMARY KEY(batch_id,row_no),
    CHECK(plan IN ('create','update','skip','review','failed')),
    CHECK(result IN ('','create','update','skip','review','failed')),
    CHECK(written_version = 0 OR business_id IS NOT NULL),
    CHECK(rollback IN ('','reverted','review'))
);
CREATE INDEX crm_import_results ON crm_import_rows(batch_id,result,row_no);
CREATE INDEX crm_import_evidence ON crm_import_rows(business_id) WHERE business_id IS NOT NULL;
CREATE INDEX crm_import_retention ON crm_import_sources(expires_at);
ALTER TABLE crm_business_revisions ADD CONSTRAINT crm_import_origin
    FOREIGN KEY(batch_id,row_no) REFERENCES crm_import_rows(batch_id,row_no);
