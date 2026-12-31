DO $$
BEGIN
    LOCK TABLE crm_intel_sources, crm_intel_subscriptions, crm_intel_events, crm_intel_articles, crm_intel_editions, crm_intel_decisions, crm_intel_impacts, crm_intel_notices IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT 1 FROM crm_intel_sources)
       OR EXISTS (SELECT 1 FROM crm_intel_subscriptions)
       OR EXISTS (SELECT 1 FROM crm_intel_events)
       OR EXISTS (SELECT 1 FROM crm_intel_articles)
       OR EXISTS (SELECT 1 FROM crm_intel_editions)
       OR EXISTS (SELECT 1 FROM crm_intel_decisions)
       OR EXISTS (SELECT 1 FROM crm_intel_impacts)
       OR EXISTS (SELECT 1 FROM crm_intel_notices) THEN
        RAISE EXCEPTION '000011_crm_intelligence contains business data';
    END IF;
    DROP INDEX crm_intel_paused;
    DROP TABLE crm_intel_notices, crm_intel_impacts, crm_intel_decisions, crm_intel_editions, crm_intel_articles, crm_intel_events, crm_intel_subscriptions, crm_intel_sources;
END $$;
