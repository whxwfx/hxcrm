DO $$
BEGIN
    LOCK TABLE crm_brands, crm_relations IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT 1 FROM crm_brands) OR EXISTS (SELECT 1 FROM crm_relations) THEN
        RAISE EXCEPTION 'CRM brands or relations have data';
    END IF;
    DROP TABLE crm_relation_changes, crm_relations, crm_brands;
END $$;
