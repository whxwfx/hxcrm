DO $$
BEGIN
    LOCK TABLE crm_communications, crm_call_recordings, crm_call_summaries, crm_automation_rules, crm_rule_runs, crm_pilot_changes IN ACCESS EXCLUSIVE MODE;
    IF EXISTS(SELECT 1 FROM crm_communications)
        OR EXISTS(SELECT 1 FROM crm_call_recordings)
        OR EXISTS(SELECT 1 FROM crm_call_summaries)
        OR EXISTS(SELECT 1 FROM crm_automation_rules)
        OR EXISTS(SELECT 1 FROM crm_rule_runs)
        OR EXISTS(SELECT 1 FROM crm_pilot_changes) THEN
        RAISE EXCEPTION '000013_crm_pilot contains business data';
    END IF;
    DROP TABLE crm_communications, crm_call_recordings, crm_call_summaries, crm_automation_rules, crm_rule_runs, crm_pilot_changes;
END $$;
