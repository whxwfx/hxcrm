DO $$
BEGIN
    LOCK TABLE crm_businesses, crm_locations, crm_people IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT 1 FROM crm_businesses) OR EXISTS (SELECT 1 FROM crm_locations) OR EXISTS (SELECT 1 FROM crm_people) THEN
        RAISE EXCEPTION 'CRM directory has data';
    END IF;
    DROP TABLE crm_decision_roles, crm_affiliations, crm_contact_preferences, crm_contacts, crm_people, crm_operations, crm_locations,
        crm_qualifications, crm_business_revisions, crm_businesses;
END $$;
