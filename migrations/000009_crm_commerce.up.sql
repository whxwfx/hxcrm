ALTER TABLE crm_responsibilities DROP CONSTRAINT crm_responsibilities_resource_type_check;
ALTER TABLE crm_responsibilities ADD CONSTRAINT crm_responsibilities_resource_type_check
 CHECK(resource_type IN ('customer','opportunity','contract','task','cooperation'));

CREATE TABLE crm_products (
 id uuid PRIMARY KEY,
 org_id uuid NOT NULL,
 line_id uuid NOT NULL REFERENCES crm_sales_lines,
 name text NOT NULL,
 unit text NOT NULL,
 currency text NOT NULL,
 price_cents bigint NOT NULL,
 actor_id uuid NOT NULL,
 request_id text NOT NULL,
 created_at timestamptz NOT NULL,
 UNIQUE(org_id,line_id,name), CHECK(price_cents>0)
);

CREATE TABLE crm_quotes (
 id uuid PRIMARY KEY,
 org_id uuid NOT NULL,
 owner_id uuid NOT NULL,
 business_id uuid NOT NULL REFERENCES crm_businesses,
 line_id uuid NOT NULL REFERENCES crm_sales_lines,
 opportunity_id uuid REFERENCES crm_opportunities,
 previous_id uuid REFERENCES crm_quotes,
 revision integer NOT NULL,
 currency text NOT NULL,
 total_cents bigint NOT NULL,
 valid_until timestamptz NOT NULL,
 note text NOT NULL,
 request_id text NOT NULL,
 created_at timestamptz NOT NULL,
 UNIQUE(previous_id), CHECK(revision>0 AND total_cents>=0)
);

CREATE TABLE crm_quote_items (
 quote_id uuid NOT NULL REFERENCES crm_quotes,
 product_id uuid NOT NULL REFERENCES crm_products,
 product_name text NOT NULL,
 unit text NOT NULL,
 quantity bigint NOT NULL,
 unit_cents bigint NOT NULL,
 PRIMARY KEY(quote_id,product_id), CHECK(quantity>0 AND unit_cents>=0)
);

CREATE TABLE crm_contracts (
 id uuid PRIMARY KEY,
 org_id uuid NOT NULL,
 business_id uuid NOT NULL REFERENCES crm_businesses,
 line_id uuid NOT NULL REFERENCES crm_sales_lines,
 responsibility_id uuid NOT NULL REFERENCES crm_responsibilities,
 quote_id uuid NOT NULL REFERENCES crm_quotes,
 previous_id uuid REFERENCES crm_contracts,
 kind text NOT NULL,
 number text NOT NULL,
 terms text NOT NULL,
 currency text NOT NULL,
 total_cents bigint NOT NULL,
 start_at timestamptz NOT NULL,
 end_at timestamptz NOT NULL,
 drafter_id uuid NOT NULL,
 reviewer_id uuid,
 signed_at timestamptz,
 state text NOT NULL,
 outstanding text NOT NULL,
 version bigint NOT NULL,
 created_at timestamptz NOT NULL,
 UNIQUE(org_id,number), UNIQUE(responsibility_id), CHECK(end_at>start_at AND version>0),
 CHECK(kind IN ('original','revision','amendment','renewal')),
 CHECK(state IN ('draft','review','approved','rejected','signed','active','expired','terminated','completed'))
);

CREATE TABLE crm_contract_parties (
 contract_id uuid NOT NULL REFERENCES crm_contracts,
 business_id uuid NOT NULL REFERENCES crm_businesses,
 role text NOT NULL,
 name text NOT NULL,
 code text NOT NULL,
 signature text NOT NULL,
 PRIMARY KEY(contract_id,business_id)
);

CREATE TABLE crm_contract_sites (
 contract_id uuid NOT NULL REFERENCES crm_contracts,
 location_id uuid NOT NULL REFERENCES crm_locations,
 operation_id uuid NOT NULL REFERENCES crm_operations,
 name text NOT NULL,
 address text NOT NULL,
 PRIMARY KEY(contract_id,location_id)
);

CREATE TABLE crm_cooperations (
 id uuid PRIMARY KEY,
 org_id uuid NOT NULL,
 business_id uuid NOT NULL REFERENCES crm_businesses,
 line_id uuid NOT NULL REFERENCES crm_sales_lines,
 customer_id uuid NOT NULL REFERENCES crm_customers,
 contract_id uuid REFERENCES crm_contracts,
 responsibility_id uuid NOT NULL REFERENCES crm_responsibilities,
 basis text NOT NULL,
 scope text NOT NULL,
 state text NOT NULL,
 outstanding text NOT NULL,
 version bigint NOT NULL,
 created_at timestamptz NOT NULL,
 ended_at timestamptz,
 UNIQUE(responsibility_id), CHECK(state IN ('preparing','implementing','running','paused','terminated')), CHECK(version>0)
);

CREATE TABLE crm_rollouts (
 cooperation_id uuid NOT NULL REFERENCES crm_cooperations,
 location_id uuid NOT NULL REFERENCES crm_locations,
 operation_id uuid NOT NULL REFERENCES crm_operations,
 installed_at timestamptz,
 trained_at timestamptz,
 live_at timestamptz,
 PRIMARY KEY(cooperation_id,location_id), CHECK(trained_at IS NULL OR installed_at IS NOT NULL), CHECK(live_at IS NULL OR trained_at IS NOT NULL)
);

CREATE INDEX crm_quote_business ON crm_quotes(business_id,line_id);
CREATE INDEX crm_contract_business ON crm_contracts(business_id,line_id,state);
CREATE INDEX crm_party_business ON crm_contract_parties(business_id);
CREATE INDEX crm_contract_parent ON crm_contracts(previous_id);
CREATE UNIQUE INDEX crm_open_cooperation ON crm_cooperations(business_id,line_id) WHERE state<>'terminated';
CREATE INDEX crm_rollout_location ON crm_rollouts(location_id);
