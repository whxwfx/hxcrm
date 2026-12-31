DO $$
BEGIN
    LOCK TABLE crm_assistant_advice IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT 1 FROM crm_assistant_advice) THEN
        RAISE EXCEPTION '000012_crm_assistant contains business data';
    END IF;
    DROP TABLE crm_assistant_advice;
END $$;
