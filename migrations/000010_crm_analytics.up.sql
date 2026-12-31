CREATE TABLE crm_metric_sources (
 id uuid PRIMARY KEY,
 org_id uuid NOT NULL,
 line_id uuid NOT NULL REFERENCES crm_sales_lines,
 system text NOT NULL,
 metric text NOT NULL,
 unit text NOT NULL,
 permission text NOT NULL,
 expires_at timestamptz NOT NULL,
 last_sync_at timestamptz,
 actor_id uuid NOT NULL,
 request_id text NOT NULL,
 created_at timestamptz NOT NULL,
 UNIQUE(org_id,line_id,system,metric)
);

CREATE TABLE crm_metric_bindings (
 id uuid PRIMARY KEY,
 source_id uuid NOT NULL REFERENCES crm_metric_sources,
 business_id uuid NOT NULL REFERENCES crm_businesses,
 external_id text NOT NULL,
 evidence text NOT NULL,
 actor_id uuid NOT NULL,
 request_id text NOT NULL,
 created_at timestamptz NOT NULL,
 UNIQUE(source_id,external_id), UNIQUE(source_id,business_id)
);

CREATE TABLE crm_metric_events (
 id uuid PRIMARY KEY,
 source_id uuid NOT NULL REFERENCES crm_metric_sources,
 event_id text NOT NULL,
 external_id text NOT NULL,
 binding_id uuid REFERENCES crm_metric_bindings,
 period text NOT NULL,
 revision bigint NOT NULL,
 value bigint NOT NULL,
 complete boolean NOT NULL,
 occurred_at timestamptz NOT NULL,
 state text NOT NULL,
 actor_id uuid NOT NULL,
 request_id text NOT NULL,
 created_at timestamptz NOT NULL,
 resolved_by uuid,
 resolved_at timestamptz,
 UNIQUE(source_id,event_id), CHECK(revision>0 AND value>=0),
 CHECK(state IN ('accepted','unmatched','conflict'))
);

CREATE TABLE crm_market_snapshots (
 id uuid PRIMARY KEY,
 org_id uuid NOT NULL,
 line_id uuid NOT NULL REFERENCES crm_sales_lines,
 batch_id uuid REFERENCES crm_import_batches,
 brand_ids jsonb NOT NULL,
 region text NOT NULL,
 definition text NOT NULL,
 period text NOT NULL,
 source_id uuid REFERENCES crm_metric_sources,
 baseline text NOT NULL,
 denominator_known boolean NOT NULL,
 actor_id uuid NOT NULL,
 request_id text NOT NULL,
 created_at timestamptz NOT NULL
);

CREATE TABLE crm_market_rows (
 snapshot_id uuid NOT NULL REFERENCES crm_market_snapshots,
 business_id uuid NOT NULL REFERENCES crm_businesses,
 name text NOT NULL,
 latitude double precision,
 longitude double precision,
 leads integer NOT NULL,
 converted integer NOT NULL,
 opportunities integer NOT NULL,
 won integer NOT NULL,
 lost integer NOT NULL,
 paused integer NOT NULL,
 signed boolean NOT NULL,
 signed_sites integer NOT NULL,
 covered boolean NOT NULL,
 live_sites integer NOT NULL,
 churned boolean NOT NULL,
 current_event_id uuid REFERENCES crm_metric_events,
 baseline_event_id uuid REFERENCES crm_metric_events,
 current_value bigint,
 baseline_value bigint,
 comparison text NOT NULL,
 PRIMARY KEY(snapshot_id,business_id)
);

CREATE UNIQUE INDEX crm_metric_revision ON crm_metric_events(source_id,external_id,period,revision) WHERE state<>'conflict';
CREATE INDEX crm_metric_period ON crm_metric_events(source_id,period,state,revision DESC);
CREATE INDEX crm_market_business ON crm_market_rows(business_id);
CREATE INDEX crm_binding_business ON crm_metric_bindings(business_id);
