CREATE TABLE crm_businesses (
    id uuid PRIMARY KEY, org_id uuid NOT NULL, owner_id uuid NOT NULL,
    code text NOT NULL, name text NOT NULL CHECK (name <> ''), address text NOT NULL, phone text NOT NULL,
    phone_locked boolean NOT NULL, address_locked boolean NOT NULL,
    status text NOT NULL CHECK (status IN ('active','cancelled','rolled_back')),
    version bigint NOT NULL CHECK (version > 0), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL
);
CREATE UNIQUE INDEX crm_business_code ON crm_businesses(code) WHERE code <> '' AND status <> 'rolled_back';
CREATE INDEX crm_business_org ON crm_businesses(org_id,id);
CREATE INDEX crm_business_owner ON crm_businesses(owner_id,id);

CREATE TABLE crm_business_revisions (
    business_id uuid NOT NULL REFERENCES crm_businesses, version bigint NOT NULL,
    name text NOT NULL, address text NOT NULL, phone text NOT NULL, status text NOT NULL,
    evidence text NOT NULL, actor_id uuid NOT NULL, request_id text NOT NULL, created_at timestamptz NOT NULL,
    batch_id uuid, row_no int, PRIMARY KEY(business_id,version)
);
CREATE INDEX crm_revision_name ON crm_business_revisions(name);
CREATE TABLE crm_qualifications (
    id uuid PRIMARY KEY, business_id uuid NOT NULL REFERENCES crm_businesses,
    kind text NOT NULL, number text NOT NULL, evidence text NOT NULL, valid_from date NOT NULL, valid_until date,
    actor_id uuid NOT NULL, created_at timestamptz NOT NULL,
    CHECK(valid_until >= valid_from), UNIQUE(business_id,kind,number,valid_from)
);
CREATE TABLE crm_locations (
    id uuid PRIMARY KEY, org_id uuid NOT NULL, owner_id uuid NOT NULL,
    name text NOT NULL, address text NOT NULL, created_at timestamptz NOT NULL
);
CREATE TABLE crm_operations (
    id uuid PRIMARY KEY, location_id uuid NOT NULL REFERENCES crm_locations, business_id uuid NOT NULL REFERENCES crm_businesses,
    start_date date NOT NULL, end_date date, evidence text NOT NULL, actor_id uuid NOT NULL, ended_by uuid,
    created_at timestamptz NOT NULL, CHECK(end_date > start_date), UNIQUE(location_id,start_date)
);
CREATE INDEX crm_operation_business ON crm_operations(business_id);
CREATE TABLE crm_people (
    id uuid PRIMARY KEY, org_id uuid NOT NULL, owner_id uuid NOT NULL,
    name text NOT NULL, source text NOT NULL, created_at timestamptz NOT NULL
);
CREATE INDEX crm_people_org ON crm_people(org_id,id);
CREATE TABLE crm_contacts (
    id uuid PRIMARY KEY, person_id uuid NOT NULL REFERENCES crm_people,
    channel text NOT NULL, value text NOT NULL, purpose text NOT NULL, source text NOT NULL,
    preferred boolean NOT NULL, refused boolean NOT NULL, expires_at timestamptz NOT NULL,
    actor_id uuid NOT NULL, updated_at timestamptz NOT NULL, version bigint NOT NULL,
    CHECK (NOT (refused AND preferred))
);
CREATE INDEX crm_contacts_person ON crm_contacts(person_id);
CREATE TABLE crm_contact_preferences (
    contact_id uuid NOT NULL REFERENCES crm_contacts, version bigint NOT NULL,
    preferred boolean NOT NULL, refused boolean NOT NULL, actor_id uuid NOT NULL,
    request_id text NOT NULL, created_at timestamptz NOT NULL,
    PRIMARY KEY(contact_id,version)
);
CREATE TABLE crm_affiliations (
    id uuid PRIMARY KEY, person_id uuid NOT NULL REFERENCES crm_people, business_id uuid NOT NULL REFERENCES crm_businesses,
    department text NOT NULL, title text NOT NULL, start_date date NOT NULL, end_date date,
    evidence text NOT NULL, actor_id uuid NOT NULL, ended_by uuid, created_at timestamptz NOT NULL,
    CHECK(end_date > start_date), UNIQUE(person_id,business_id,department,title,start_date)
);
CREATE INDEX crm_affiliation_business ON crm_affiliations(business_id);
CREATE TABLE crm_decision_roles (
    id uuid PRIMARY KEY, affiliation_id uuid NOT NULL REFERENCES crm_affiliations,
    business_line text NOT NULL, role text NOT NULL, evidence text NOT NULL, actor_id uuid NOT NULL,
    created_at timestamptz NOT NULL, UNIQUE(affiliation_id,business_line,role)
);
