CREATE TABLE crm_activities (
 id uuid PRIMARY KEY, business_id uuid NOT NULL REFERENCES crm_businesses, org_id uuid NOT NULL, owner_id uuid NOT NULL,
 kind text NOT NULL, occurred_at timestamptz NOT NULL, summary text NOT NULL, objection text NOT NULL, participants jsonb NOT NULL,
 request_id text NOT NULL, created_at timestamptz NOT NULL
);
CREATE INDEX crm_activity_timeline ON crm_activities(business_id,occurred_at DESC);
CREATE TABLE crm_activity_links (
 activity_id uuid NOT NULL REFERENCES crm_activities, responsibility_id uuid NOT NULL REFERENCES crm_responsibilities,
 PRIMARY KEY(activity_id,responsibility_id)
);
CREATE INDEX crm_activity_target ON crm_activity_links(responsibility_id,activity_id);
CREATE TABLE crm_sales_attachments (
 id uuid PRIMARY KEY, activity_id uuid NOT NULL REFERENCES crm_activities, name text NOT NULL, purpose text NOT NULL,
 content bytea NOT NULL, expires_at timestamptz NOT NULL, actor_id uuid NOT NULL, request_id text NOT NULL, created_at timestamptz NOT NULL
);
CREATE INDEX crm_attachment_parent ON crm_sales_attachments(activity_id);
CREATE INDEX crm_attachment_expiry ON crm_sales_attachments(expires_at);
CREATE TABLE crm_sales_tasks (
 id uuid PRIMARY KEY, business_id uuid NOT NULL REFERENCES crm_businesses, responsibility_id uuid NOT NULL UNIQUE REFERENCES crm_responsibilities,
 activity_id uuid REFERENCES crm_activities, contact_id uuid REFERENCES crm_contacts, purpose text NOT NULL,
 kind text NOT NULL CHECK(kind IN ('commitment','visit','todo','contact')), title text NOT NULL, due_at timestamptz NOT NULL,
 remind_at timestamptz NOT NULL, state text NOT NULL CHECK(state IN ('open','doing','done','cancelled')),
 version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL, CHECK(remind_at<=due_at),
 CHECK((kind='contact')=(contact_id IS NOT NULL))
);
CREATE INDEX crm_task_business ON crm_sales_tasks(business_id,due_at);
CREATE INDEX crm_task_due ON crm_sales_tasks(remind_at) WHERE state IN ('open','doing');
CREATE TABLE crm_reminder_settings (
 user_id uuid PRIMARY KEY, frequency text NOT NULL CHECK(frequency IN ('off','once','hourly','daily')),
 offset_minutes integer NOT NULL, quiet_start integer NOT NULL, quiet_end integer NOT NULL, updated_at timestamptz NOT NULL
);
CREATE TABLE crm_sales_notices (
 id uuid PRIMARY KEY, task_id uuid NOT NULL REFERENCES crm_sales_tasks, user_id uuid NOT NULL,
 cycle text NOT NULL, created_at timestamptz NOT NULL, read_at timestamptz, UNIQUE(task_id,user_id,cycle)
);
CREATE INDEX crm_notice_owner ON crm_sales_notices(user_id,created_at DESC);
