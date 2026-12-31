CREATE TABLE crm_responsibilities (
    id uuid PRIMARY KEY,
    resource_type text NOT NULL CHECK (resource_type IN ('customer', 'opportunity', 'contract', 'task')),
    resource_id uuid NOT NULL,
    org_id uuid NOT NULL,
    owner_id uuid,
    created_by uuid NOT NULL,
    status text NOT NULL CHECK (status IN ('assigned', 'pending', 'unassigned')),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (resource_type, resource_id),
    CHECK ((owner_id IS NULL) = (status = 'unassigned'))
);
CREATE INDEX crm_responsibilities_owner ON crm_responsibilities (owner_id, id);
CREATE INDEX crm_responsibilities_org ON crm_responsibilities (org_id, status, id);

CREATE TABLE crm_responsibility_changes (
    responsibility_id uuid NOT NULL REFERENCES crm_responsibilities (id),
    version bigint NOT NULL CHECK (version > 0),
    action text NOT NULL CHECK (action IN ('register', 'release', 'transfer', 'accept')),
    org_id uuid NOT NULL,
    owner_id uuid,
    actor_id uuid NOT NULL,
    request_id varchar(64) NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (responsibility_id, version),
    CHECK ((owner_id IS NULL) = (action = 'release'))
);
