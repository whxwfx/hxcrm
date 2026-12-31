CREATE TABLE crm_brands (
    id uuid PRIMARY KEY, org_id uuid NOT NULL, owner_id uuid NOT NULL,
    name text NOT NULL CHECK (name <> ''), request_id text NOT NULL, created_at timestamptz NOT NULL
);
CREATE INDEX crm_brand_org ON crm_brands(org_id,id);

-- 方向固定。生成列给多态端点提供真正的外键，UUID 相同也不串类型。
CREATE TABLE crm_relations (
    id uuid PRIMARY KEY, org_id uuid NOT NULL, owner_id uuid NOT NULL,
    from_type text NOT NULL CHECK (from_type IN ('business','person')), from_id uuid NOT NULL,
    to_type text NOT NULL CHECK (to_type IN ('business','brand')), to_id uuid NOT NULL,
    from_business uuid GENERATED ALWAYS AS (CASE WHEN from_type='business' THEN from_id END) STORED REFERENCES crm_businesses,
    from_person uuid GENERATED ALWAYS AS (CASE WHEN from_type='person' THEN from_id END) STORED REFERENCES crm_people,
    to_business uuid GENERATED ALWAYS AS (CASE WHEN to_type='business' THEN to_id END) STORED REFERENCES crm_businesses,
    to_brand uuid GENERATED ALWAYS AS (CASE WHEN to_type='brand' THEN to_id END) STORED REFERENCES crm_brands,
    kind text NOT NULL, ratio_bps integer, participation_scope text NOT NULL,
    start_date date NOT NULL, end_date date, discovered_at timestamptz NOT NULL,
    state text NOT NULL CHECK(state IN ('pending','verified','rejected')),
    version bigint NOT NULL CHECK(version>0), proof_version bigint,
    created_at timestamptz NOT NULL,
    CHECK(from_type<>to_type OR from_id<>to_id),
    CHECK(end_date>start_date),
    CHECK((to_type='brand' AND from_type='business' AND kind IN ('holder','operator','franchise','license'))
       OR (to_type='business' AND kind IN ('equity','control','association') AND participation_scope='')),
    CHECK(ratio_bps IS NULL OR (kind='equity' AND ratio_bps BETWEEN 1 AND 10000)),
    CHECK((state='verified') = (proof_version IS NOT NULL))
);
CREATE INDEX crm_relation_from ON crm_relations(from_type,from_id,id);
CREATE INDEX crm_relation_to ON crm_relations(to_type,to_id,id);
CREATE INDEX crm_relation_org ON crm_relations(org_id,state,id);

-- 初始登记、补证、核实和结束都追加快照，证据不随状态变更被覆盖。
CREATE TABLE crm_relation_changes (
    relation_id uuid NOT NULL REFERENCES crm_relations, version bigint NOT NULL,
    action text NOT NULL CHECK(action IN ('register','evidence','verify','reject','end','cancel')),
    state text NOT NULL CHECK(state IN ('pending','verified','rejected')),
    end_date date, proof_version bigint, note text NOT NULL,
    source text NOT NULL, basis text NOT NULL, confidence integer NOT NULL CHECK(confidence BETWEEN 0 AND 100),
    inferred boolean NOT NULL, discovered_at timestamptz,
    actor_id uuid NOT NULL, request_id text NOT NULL, created_at timestamptz NOT NULL,
    PRIMARY KEY(relation_id,version),
    CHECK((state='verified') = (proof_version IS NOT NULL)),
    CHECK(proof_version < version),
    FOREIGN KEY(relation_id,proof_version) REFERENCES crm_relation_changes(relation_id,version),
    CHECK ((action IN ('register','evidence')) = (discovered_at IS NOT NULL)),
    CHECK (discovered_at IS NULL OR (source<>'' AND basis<>''))
);
