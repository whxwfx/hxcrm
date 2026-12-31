-- 仅允许空表回退，防止删除已登记的责任关系与审计记录。
DO $$
BEGIN
    LOCK TABLE crm_responsibilities, crm_responsibility_changes IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT 1 FROM crm_responsibilities) THEN
        RAISE EXCEPTION 'CRM responsibilities exist, preserve ownership and audit records';
    END IF;
    DROP TABLE crm_responsibility_changes;
    DROP TABLE crm_responsibilities;
END $$;
