DO $$
BEGIN
 LOCK TABLE crm_metric_sources, crm_metric_bindings, crm_metric_events, crm_market_snapshots, crm_market_rows IN ACCESS EXCLUSIVE MODE;
 IF EXISTS(SELECT 1 FROM crm_metric_sources)
 OR EXISTS(SELECT 1 FROM crm_metric_bindings)
 OR EXISTS(SELECT 1 FROM crm_metric_events)
 OR EXISTS(SELECT 1 FROM crm_market_snapshots)
 OR EXISTS(SELECT 1 FROM crm_market_rows) THEN
   RAISE EXCEPTION '000010_crm_analytics contains business data';
 END IF;
 DROP TABLE crm_market_rows, crm_market_snapshots, crm_metric_events, crm_metric_bindings, crm_metric_sources;
 
END $$;
