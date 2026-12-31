CREATE TABLE crm_automation_rules (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    business_id uuid NOT NULL REFERENCES crm_businesses,
    line_id uuid NOT NULL REFERENCES crm_sales_lines,
    name text NOT NULL,
    trigger text NOT NULL,
    source_id uuid NOT NULL,
    opportunity_id uuid REFERENCES crm_opportunities,
    threshold bigint NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    delay_minutes integer NOT NULL,
    action text NOT NULL,
    title text NOT NULL,
    contact_id uuid REFERENCES crm_contacts,
    purpose text NOT NULL,
    channel text NOT NULL,
    account text NOT NULL,
    state text NOT NULL,
    version bigint NOT NULL CHECK (version>0),
    publisher_id uuid,
    executor_id uuid,
    request_id text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CHECK (trigger IN ('policy','decline')),
    CHECK (action IN ('task','message')),
    CHECK (starts_at < ends_at),
    CHECK (state IN ('draft','simulated','approved','active','rejected','paused','disabled'))
);

CREATE TABLE crm_communications (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    business_id uuid NOT NULL REFERENCES crm_businesses,
    contact_id uuid NOT NULL REFERENCES crm_contacts,
    person_id uuid NOT NULL REFERENCES crm_people,
    purpose text NOT NULL,
    channel text NOT NULL,
    account text NOT NULL,
    external_id text NOT NULL,
    direction text NOT NULL,
    parent_id uuid REFERENCES crm_communications,
    rule_id uuid REFERENCES crm_automation_rules,
    body text NOT NULL,
    due_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL,
    request_id text NOT NULL,
    state text NOT NULL,
    version bigint NOT NULL CHECK (version>0),
    attempts integer NOT NULL,
    result text NOT NULL,
    receipt text NOT NULL,
    reviewed_by uuid,
    updated_at timestamptz NOT NULL,
    UNIQUE(org_id,account,direction,external_id),
    CHECK (direction IN ('inbound','outbound')),
    CHECK (channel IN ('phone','sms','email','wechat')),
    CHECK (attempts BETWEEN 0 AND 3),
    CHECK (state IN ('received','draft','queued','cancelled','unknown','sent','failed','rejected'))
);

CREATE TABLE crm_call_recordings (
    communication_id uuid PRIMARY KEY REFERENCES crm_communications,
    consent text NOT NULL,
    audio bytea NOT NULL,
    transcript text NOT NULL,
    state text NOT NULL,
    version bigint NOT NULL CHECK (version>0),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL,
    actor_id uuid NOT NULL,
    request_id text NOT NULL,
    CHECK (state IN ('recorded','failed','transcribed','manual'))
);

CREATE TABLE crm_call_summaries (
    transcript_version bigint NOT NULL,
    id uuid PRIMARY KEY,
    communication_id uuid NOT NULL REFERENCES crm_communications,
    content text NOT NULL,
    promise text NOT NULL,
    promisor_id uuid,
    due_at timestamptz,
    state text NOT NULL,
    version bigint NOT NULL CHECK (version>0),
    actor_id uuid NOT NULL,
    request_id text NOT NULL,
    created_at timestamptz NOT NULL,
    reviewed_by uuid,
    task_id uuid REFERENCES crm_sales_tasks,
    UNIQUE(communication_id), UNIQUE(task_id),
    CHECK (state IN ('draft','approved','rejected'))
);

CREATE TABLE crm_rule_runs (
    id uuid PRIMARY KEY,
    rule_id uuid NOT NULL REFERENCES crm_automation_rules,
    event_id uuid NOT NULL,
    base_id uuid,
    revision bigint NOT NULL,
    period text NOT NULL,
    business_id uuid NOT NULL REFERENCES crm_businesses,
    action text NOT NULL,
    state text NOT NULL,
    task_id uuid REFERENCES crm_sales_tasks,
    communication_id uuid REFERENCES crm_communications,
    actor_id uuid NOT NULL,
    request_id text NOT NULL,
    created_at timestamptz NOT NULL,
    version bigint NOT NULL CHECK (version>0),
    UNIQUE(rule_id,event_id,action), UNIQUE(communication_id), UNIQUE(task_id),
    CHECK (state IN ('created','queued','compensated','correction'))
);

CREATE TABLE crm_pilot_changes (
    id uuid PRIMARY KEY,
    resource_id uuid NOT NULL,
    kind text NOT NULL,
    version bigint NOT NULL CHECK (version>0),
    action text NOT NULL,
    state text NOT NULL,
    actor_id uuid NOT NULL,
    request_id text NOT NULL,
    note text NOT NULL,
    created_at timestamptz NOT NULL,
    UNIQUE(kind,resource_id,version)
);

CREATE INDEX crm_pilot_due ON crm_communications(due_at,id) WHERE state='queued';
CREATE INDEX crm_pilot_contact ON crm_communications(contact_id,state);
CREATE INDEX crm_pilot_owner ON crm_communications(org_id,owner_id,created_at DESC);
CREATE INDEX crm_pilot_rule ON crm_communications(rule_id,state);
CREATE INDEX crm_pilot_sweep ON crm_call_recordings(expires_at);
CREATE INDEX crm_pilot_active ON crm_automation_rules(updated_at,id) WHERE state='active';
CREATE UNIQUE INDEX crm_pilot_receipt ON crm_communications(account,receipt) WHERE receipt<>'' AND state='sent';
