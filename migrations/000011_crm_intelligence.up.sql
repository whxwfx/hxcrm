CREATE TABLE crm_intel_sources (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    name text NOT NULL,
    host text NOT NULL,
    kind text NOT NULL,
    license text NOT NULL,
    expires_at timestamptz,
    actor_id uuid NOT NULL,
    request_id text NOT NULL,
    created_at timestamptz NOT NULL,
    disabled_at timestamptz,
    disabled_by uuid,
    CHECK(kind IN ('official','reference'))
);

CREATE TABLE crm_intel_subscriptions (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    line_id uuid NOT NULL REFERENCES crm_sales_lines,
    source_id uuid REFERENCES crm_intel_sources,
    region text NOT NULL,
    industry text NOT NULL,
    keywords jsonb NOT NULL,
    request_id text NOT NULL,
    created_at timestamptz NOT NULL,
    cancelled_at timestamptz
);

CREATE TABLE crm_intel_events (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    issuer text NOT NULL,
    document_no text NOT NULL,
    created_at timestamptz NOT NULL,
    UNIQUE(org_id,issuer,document_no)
);

CREATE TABLE crm_intel_articles (
    id uuid PRIMARY KEY,
    event_id uuid NOT NULL REFERENCES crm_intel_events,
    source_id uuid NOT NULL REFERENCES crm_intel_sources,
    external_id text NOT NULL,
    link text NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    kind text NOT NULL,
    original boolean NOT NULL,
    revision bigint NOT NULL,
    line_id uuid NOT NULL REFERENCES crm_sales_lines,
    region text NOT NULL,
    keywords jsonb NOT NULL,
    published_at timestamptz NOT NULL,
    effective_at timestamptz,
    actor_id uuid NOT NULL,
    request_id text NOT NULL,
    created_at timestamptz NOT NULL,
    UNIQUE(source_id,external_id),
    CHECK(kind IN ('formal','consultation') AND revision>0)
);

CREATE TABLE crm_intel_editions (
    id uuid PRIMARY KEY,
    event_id uuid NOT NULL REFERENCES crm_intel_events,
    article_id uuid NOT NULL REFERENCES crm_intel_articles,
    kind text NOT NULL,
    revision bigint NOT NULL,
    title text NOT NULL,
    region text NOT NULL,
    line_id uuid NOT NULL REFERENCES crm_sales_lines,
    keywords jsonb NOT NULL,
    published_at timestamptz NOT NULL,
    effective_at timestamptz,
    state text NOT NULL,
    version bigint NOT NULL,
    created_at timestamptz NOT NULL,
    UNIQUE(event_id,kind,revision),
    UNIQUE(article_id),
    CHECK(state IN ('pending','published','rejected','withdrawn') AND version>0 AND revision>0)
);

CREATE TABLE crm_intel_decisions (
    edition_id uuid NOT NULL REFERENCES crm_intel_editions,
    version bigint NOT NULL,
    action text NOT NULL,
    note text NOT NULL,
    actor_id uuid NOT NULL,
    request_id text NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY(edition_id,version),
    CHECK(action IN ('publish','reject','withdraw'))
);

CREATE TABLE crm_intel_impacts (
    edition_id uuid NOT NULL REFERENCES crm_intel_editions,
    opportunity_id uuid NOT NULL REFERENCES crm_opportunities,
    business_id uuid NOT NULL REFERENCES crm_businesses,
    owner_id uuid NOT NULL,
    opportunity_version bigint NOT NULL,
    assignment_version bigint NOT NULL,
    business_version bigint NOT NULL,
    name text NOT NULL,
    region text NOT NULL,
    reason text NOT NULL,
    keyword text NOT NULL,
    review_at timestamptz,
    PRIMARY KEY(edition_id,opportunity_id)
);

CREATE TABLE crm_intel_notices (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    event_id uuid NOT NULL REFERENCES crm_intel_events,
    edition_id uuid NOT NULL REFERENCES crm_intel_editions,
    action text NOT NULL,
    created_at timestamptz NOT NULL,
    read_at timestamptz,
    UNIQUE(user_id,edition_id,action),
    CHECK(action IN ('publish','withdraw'))
);

CREATE UNIQUE INDEX crm_intel_active_host ON crm_intel_sources(org_id,host) WHERE disabled_at IS NULL;
CREATE INDEX crm_intel_topics ON crm_intel_subscriptions(org_id,line_id,region) WHERE cancelled_at IS NULL;
CREATE INDEX crm_intel_subscriber ON crm_intel_subscriptions(user_id,created_at);
CREATE INDEX crm_intel_articles_by_event ON crm_intel_articles(event_id,created_at);
CREATE INDEX crm_intel_inbox ON crm_intel_notices(user_id,created_at DESC);
CREATE INDEX crm_intel_business ON crm_intel_impacts(business_id);
CREATE INDEX crm_intel_paused ON crm_opportunities(line_id,business_id) WHERE state='paused';
