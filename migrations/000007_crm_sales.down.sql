DO $$
BEGIN
 LOCK TABLE crm_sales_lines, crm_sales_changes IN ACCESS EXCLUSIVE MODE;
 IF EXISTS(SELECT 1 FROM crm_sales_lines) OR EXISTS(SELECT 1 FROM crm_sales_changes) THEN
    RAISE EXCEPTION 'CRM sales records must be preserved';
 END IF;
 DROP TABLE crm_sales_changes,crm_sales_members,crm_customer_lines,crm_customers,crm_opportunities,crm_sales_leads,crm_sales_lines;
END $$;
