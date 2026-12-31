DO $$
BEGIN
 LOCK TABLE crm_products, crm_quotes, crm_quote_items, crm_contracts, crm_contract_parties, crm_contract_sites, crm_cooperations, crm_rollouts IN ACCESS EXCLUSIVE MODE;
 IF EXISTS(SELECT 1 FROM crm_products)
 OR EXISTS(SELECT 1 FROM crm_quotes)
 OR EXISTS(SELECT 1 FROM crm_quote_items)
 OR EXISTS(SELECT 1 FROM crm_contracts)
 OR EXISTS(SELECT 1 FROM crm_contract_parties)
 OR EXISTS(SELECT 1 FROM crm_contract_sites)
 OR EXISTS(SELECT 1 FROM crm_cooperations)
 OR EXISTS(SELECT 1 FROM crm_rollouts) THEN
   RAISE EXCEPTION '000009_crm_commerce contains business data';
 END IF;
 DROP TABLE crm_rollouts, crm_cooperations, crm_contract_sites, crm_contract_parties, crm_contracts, crm_quote_items, crm_quotes, crm_products;
 ALTER TABLE crm_responsibilities DROP CONSTRAINT crm_responsibilities_resource_type_check;
ALTER TABLE crm_responsibilities ADD CONSTRAINT crm_responsibilities_resource_type_check
 CHECK(resource_type IN ('customer','opportunity','contract','task'));

END $$;
