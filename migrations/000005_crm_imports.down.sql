DO $$
BEGIN
    LOCK TABLE crm_import_sources IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT 1 FROM crm_import_sources) THEN
        RAISE EXCEPTION 'CRM imports have data';
    END IF;
    ALTER TABLE crm_business_revisions DROP CONSTRAINT crm_import_origin;
    DROP TABLE crm_import_rows, crm_import_batches, crm_import_sources;
END $$;
