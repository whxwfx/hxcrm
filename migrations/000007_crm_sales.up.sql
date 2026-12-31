CREATE TABLE crm_sales_lines (
 id uuid PRIMARY KEY, org_id uuid NOT NULL, name text NOT NULL, sources jsonb NOT NULL, stages jsonb NOT NULL,
 actor_id uuid NOT NULL, request_id text NOT NULL, created_at timestamptz NOT NULL, UNIQUE(org_id,name)
);
CREATE TABLE crm_sales_leads (
 id uuid PRIMARY KEY, business_id uuid NOT NULL REFERENCES crm_businesses, line_id uuid NOT NULL REFERENCES crm_sales_lines,
 org_id uuid NOT NULL, owner_id uuid, source text NOT NULL, batch_id uuid, row_no integer,
 state text NOT NULL CHECK(state IN ('open','claimed','assessing','deferred','invalid','converted')),
 round integer NOT NULL CHECK(round>0), assessment text NOT NULL, resume_when text NOT NULL,
 version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL,
 CHECK ((batch_id IS NULL)=(row_no IS NULL)), FOREIGN KEY(batch_id,row_no) REFERENCES crm_import_rows
);
CREATE UNIQUE INDEX crm_active_lead ON crm_sales_leads(business_id,line_id) WHERE state NOT IN ('invalid','converted');
CREATE INDEX crm_lead_owner ON crm_sales_leads(owner_id,state);
CREATE TABLE crm_opportunities (
 id uuid PRIMARY KEY, business_id uuid NOT NULL REFERENCES crm_businesses, line_id uuid NOT NULL REFERENCES crm_sales_lines,
 responsibility_id uuid NOT NULL UNIQUE REFERENCES crm_responsibilities, lead_id uuid UNIQUE REFERENCES crm_sales_leads,
 previous_id uuid UNIQUE REFERENCES crm_opportunities, needs text NOT NULL, decision_chain text NOT NULL,
 stage text NOT NULL CHECK(stage IN ('needs','demo','negotiation','signing')),
 state text NOT NULL CHECK(state IN ('active','paused','lost','won')), next_step text NOT NULL,
 amount_cents bigint NOT NULL CHECK(amount_cents>=0), probability integer NOT NULL CHECK(probability BETWEEN 0 AND 100),
 expected_at timestamptz, review_at timestamptz, reason text NOT NULL, evidence text NOT NULL,
 version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL
);
CREATE UNIQUE INDEX crm_active_opportunity ON crm_opportunities(business_id,line_id) WHERE state IN ('active','paused');
CREATE INDEX crm_opportunity_review ON crm_opportunities(review_at) WHERE state='paused';
CREATE TABLE crm_customers (
 id uuid PRIMARY KEY, business_id uuid NOT NULL UNIQUE REFERENCES crm_businesses,
 responsibility_id uuid NOT NULL UNIQUE REFERENCES crm_responsibilities, tier text NOT NULL,
 state text NOT NULL CHECK(state IN ('active','historical')), version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL
);
CREATE TABLE crm_customer_lines (
 customer_id uuid NOT NULL REFERENCES crm_customers, line_id uuid NOT NULL REFERENCES crm_sales_lines,
 state text NOT NULL CHECK(state IN ('active','paused','ended')), proof_type text NOT NULL CHECK(proof_type IN ('historical','effective','exception')),
 evidence text NOT NULL, updated_at timestamptz NOT NULL, PRIMARY KEY(customer_id,line_id)
);
CREATE TABLE crm_sales_members (
 responsibility_id uuid NOT NULL REFERENCES crm_responsibilities, user_id uuid NOT NULL, actor_id uuid NOT NULL, request_id text NOT NULL,
 created_at timestamptz NOT NULL, PRIMARY KEY(responsibility_id,user_id)
);
CREATE INDEX crm_sales_member_user ON crm_sales_members(user_id);
CREATE TABLE crm_sales_changes (
 resource_type text NOT NULL, resource_id uuid NOT NULL, version bigint NOT NULL, action text NOT NULL,
 state text NOT NULL, stage text NOT NULL, note text NOT NULL, actor_id uuid NOT NULL, request_id text NOT NULL,
 created_at timestamptz NOT NULL, snapshot jsonb NOT NULL, PRIMARY KEY(resource_type,resource_id,version)
);
