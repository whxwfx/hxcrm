DO $$
BEGIN
 LOCK TABLE crm_activities,crm_sales_tasks,crm_reminder_settings IN ACCESS EXCLUSIVE MODE;
 IF EXISTS(SELECT 1 FROM crm_activities) OR EXISTS(SELECT 1 FROM crm_sales_tasks) OR EXISTS(SELECT 1 FROM crm_reminder_settings) THEN
    RAISE EXCEPTION 'CRM workbench records must be preserved';
 END IF;
 DROP TABLE crm_sales_notices,crm_reminder_settings,crm_sales_tasks,crm_sales_attachments,crm_activity_links,crm_activities;
END $$;
