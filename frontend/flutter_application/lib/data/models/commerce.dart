import 'api.dart';
import 'sales.dart';

class Product {
  const Product({
    required this.id,
    required this.orgID,
    required this.lineID,
    required this.name,
    required this.unit,
    required this.currency,
    required this.priceCents,
    required this.createdAt,
  });
  final String id;
  final String orgID;
  final String lineID;
  final String name;
  final String unit;
  final String currency;
  final int priceCents;
  final DateTime? createdAt;
  factory Product.fromJson(Map<String, dynamic> json) => Product(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        lineID: asString(json['lineID']),
        name: asString(json['name']),
        unit: asString(json['unit']),
        currency: asString(json['currency']),
        priceCents: asInt(json['priceCents']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class Quote {
  const Quote({
    required this.id,
    required this.orgID,
    required this.ownerID,
    required this.businessID,
    required this.lineID,
    this.opportunityID,
    required this.revision,
    required this.currency,
    required this.totalCents,
    required this.validUntil,
    required this.note,
    required this.createdAt,
  });
  final String id;
  final String orgID;
  final String ownerID;
  final String businessID;
  final String lineID;
  final String? opportunityID;
  final int revision;
  final String currency;
  final int totalCents;
  final DateTime? validUntil;
  final String note;
  final DateTime? createdAt;
  factory Quote.fromJson(Map<String, dynamic> json) => Quote(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        ownerID: asString(json['ownerID']),
        businessID: asString(json['businessID']),
        lineID: asString(json['lineID']),
        opportunityID: asStringOrNull(json['opportunityID']),
        revision: asInt(json['revision']),
        currency: asString(json['currency']),
        totalCents: asInt(json['totalCents']),
        validUntil: asDateTime(json['validUntil']),
        note: asString(json['note']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class QuoteItem {
  const QuoteItem({
    required this.quoteID,
    required this.productID,
    required this.productName,
    required this.unit,
    required this.quantity,
    required this.unitCents,
  });
  final String quoteID;
  final String productID;
  final String productName;
  final String unit;
  final int quantity;
  final int unitCents;
  factory QuoteItem.fromJson(Map<String, dynamic> json) => QuoteItem(
        quoteID: asString(json['quoteID']),
        productID: asString(json['productID']),
        productName: asString(json['productName']),
        unit: asString(json['unit']),
        quantity: asInt(json['quantity']),
        unitCents: asInt(json['unitCents']),
      );
}

class QuoteView {
  const QuoteView({required this.quote, required this.items});
  final Quote quote;
  final List<QuoteItem> items;
  factory QuoteView.fromJson(Map<String, dynamic> json) => QuoteView(
        quote: Quote.fromJson(asMap(json['quote'])),
        items: asMapList(json['items']).map(QuoteItem.fromJson).toList(),
      );
}

class Contract {
  const Contract({
    required this.id,
    required this.orgID,
    required this.businessID,
    required this.lineID,
    required this.responsibilityID,
    required this.quoteID,
    required this.kind,
    required this.number,
    required this.terms,
    required this.currency,
    required this.totalCents,
    required this.startAt,
    required this.endAt,
    required this.state,
    required this.outstanding,
    required this.version,
    required this.createdAt,
    this.ownerID,
    required this.assignmentVersion,
    required this.assignmentStatus,
  });
  final String id;
  final String orgID;
  final String businessID;
  final String lineID;
  final String responsibilityID;
  final String quoteID;
  final String kind;
  final String number;
  final String terms;
  final String currency;
  final int totalCents;
  final DateTime? startAt;
  final DateTime? endAt;
  final String state;
  final String outstanding;
  final int version;
  final DateTime? createdAt;
  final String? ownerID;
  final int assignmentVersion;
  final String assignmentStatus;
  factory Contract.fromJson(Map<String, dynamic> json) => Contract(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        businessID: asString(json['businessID']),
        lineID: asString(json['lineID']),
        responsibilityID: asString(json['responsibilityID']),
        quoteID: asString(json['quoteID']),
        kind: asString(json['kind']),
        number: asString(json['number']),
        terms: asString(json['terms']),
        currency: asString(json['currency']),
        totalCents: asInt(json['totalCents']),
        startAt: asDateTime(json['startAt']),
        endAt: asDateTime(json['endAt']),
        state: asString(json['state']),
        outstanding: asString(json['outstanding']),
        version: asInt(json['version']),
        createdAt: asDateTime(json['createdAt']),
        ownerID: asStringOrNull(json['ownerID']),
        assignmentVersion: asInt(json['assignmentVersion']),
        assignmentStatus: asString(json['assignmentStatus']),
      );
}

class ContractParty {
  const ContractParty({
    required this.businessID,
    required this.role,
    required this.name,
    required this.code,
    required this.signature,
  });
  final String businessID;
  final String role;
  final String name;
  final String code;
  final String signature;
  factory ContractParty.fromJson(Map<String, dynamic> json) => ContractParty(
        businessID: asString(json['businessID']),
        role: asString(json['role']),
        name: asString(json['name']),
        code: asString(json['code']),
        signature: asString(json['signature']),
      );
}

class ContractSite {
  const ContractSite({
    required this.locationID,
    required this.name,
    required this.address,
  });
  final String locationID;
  final String name;
  final String address;
  factory ContractSite.fromJson(Map<String, dynamic> json) => ContractSite(
        locationID: asString(json['locationID']),
        name: asString(json['name']),
        address: asString(json['address']),
      );
}

class ContractView {
  const ContractView({
    required this.contract,
    required this.parties,
    required this.sites,
    required this.history,
    required this.quote,
  });
  final Contract contract;
  final List<ContractParty> parties;
  final List<ContractSite> sites;
  final List<SalesChange> history;
  final QuoteView quote;
  factory ContractView.fromJson(Map<String, dynamic> json) => ContractView(
        contract: Contract.fromJson(asMap(json['contract'])),
        parties: asMapList(json['parties']).map(ContractParty.fromJson).toList(),
        sites: asMapList(json['sites']).map(ContractSite.fromJson).toList(),
        history: asMapList(json['history']).map(SalesChange.fromJson).toList(),
        quote: QuoteView.fromJson(asMap(json['quote'])),
      );
}

class Cooperation {
  const Cooperation({
    required this.id,
    required this.orgID,
    required this.businessID,
    required this.lineID,
    required this.customerID,
    this.contractID,
    required this.responsibilityID,
    required this.basis,
    required this.scope,
    required this.state,
    required this.outstanding,
    required this.version,
    required this.createdAt,
    this.ownerID,
    required this.assignmentVersion,
    required this.assignmentStatus,
  });
  final String id;
  final String orgID;
  final String businessID;
  final String lineID;
  final String customerID;
  final String? contractID;
  final String responsibilityID;
  final String basis;
  final String scope;
  final String state;
  final String outstanding;
  final int version;
  final DateTime? createdAt;
  final String? ownerID;
  final int assignmentVersion;
  final String assignmentStatus;
  factory Cooperation.fromJson(Map<String, dynamic> json) => Cooperation(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        businessID: asString(json['businessID']),
        lineID: asString(json['lineID']),
        customerID: asString(json['customerID']),
        contractID: asStringOrNull(json['contractID']),
        responsibilityID: asString(json['responsibilityID']),
        basis: asString(json['basis']),
        scope: asString(json['scope']),
        state: asString(json['state']),
        outstanding: asString(json['outstanding']),
        version: asInt(json['version']),
        createdAt: asDateTime(json['createdAt']),
        ownerID: asStringOrNull(json['ownerID']),
        assignmentVersion: asInt(json['assignmentVersion']),
        assignmentStatus: asString(json['assignmentStatus']),
      );
}

class Rollout {
  const Rollout({
    required this.locationID,
    this.installedAt,
    this.trainedAt,
    this.liveAt,
  });
  final String locationID;
  final DateTime? installedAt;
  final DateTime? trainedAt;
  final DateTime? liveAt;
  factory Rollout.fromJson(Map<String, dynamic> json) => Rollout(
        locationID: asString(json['locationID']),
        installedAt: asDateTime(json['installedAt']),
        trainedAt: asDateTime(json['trainedAt']),
        liveAt: asDateTime(json['liveAt']),
      );
}

class CooperationView {
  const CooperationView({
    required this.cooperation,
    required this.sites,
    required this.members,
    required this.history,
    required this.live,
  });
  final Cooperation cooperation;
  final List<Rollout> sites;
  final List<String> members;
  final List<SalesChange> history;
  final int live;
  factory CooperationView.fromJson(Map<String, dynamic> json) => CooperationView(
        cooperation: Cooperation.fromJson(asMap(json['cooperation'])),
        sites: asMapList(json['sites']).map(Rollout.fromJson).toList(),
        members: asStringList(json['members']),
        history: asMapList(json['history']).map(SalesChange.fromJson).toList(),
        live: asInt(json['live']),
      );
}

class MetricSource {
  const MetricSource({
    required this.id,
    required this.orgID,
    required this.lineID,
    required this.system,
    required this.metric,
    required this.unit,
    required this.permission,
    required this.expiresAt,
    this.lastSyncAt,
  });
  final String id;
  final String orgID;
  final String lineID;
  final String system;
  final String metric;
  final String unit;
  final String permission;
  final DateTime? expiresAt;
  final DateTime? lastSyncAt;
  factory MetricSource.fromJson(Map<String, dynamic> json) => MetricSource(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        lineID: asString(json['lineID']),
        system: asString(json['system']),
        metric: asString(json['metric']),
        unit: asString(json['unit']),
        permission: asString(json['permission']),
        expiresAt: asDateTime(json['expiresAt']),
        lastSyncAt: asDateTime(json['lastSyncAt']),
      );
}

class MetricBinding {
  const MetricBinding({
    required this.id,
    required this.sourceID,
    required this.businessID,
    required this.externalID,
    required this.evidence,
  });
  final String id;
  final String sourceID;
  final String businessID;
  final String externalID;
  final String evidence;
  factory MetricBinding.fromJson(Map<String, dynamic> json) => MetricBinding(
        id: asString(json['id']),
        sourceID: asString(json['sourceID']),
        businessID: asString(json['businessID']),
        externalID: asString(json['externalID']),
        evidence: asString(json['evidence']),
      );
}

class MetricEvent {
  const MetricEvent({
    required this.id,
    required this.sourceID,
    required this.eventID,
    required this.externalID,
    required this.period,
    required this.revision,
    required this.value,
    required this.complete,
    required this.state,
  });
  final String id;
  final String sourceID;
  final String eventID;
  final String externalID;
  final String period;
  final int revision;
  final int value;
  final bool complete;
  final String state;
  factory MetricEvent.fromJson(Map<String, dynamic> json) => MetricEvent(
        id: asString(json['id']),
        sourceID: asString(json['sourceID']),
        eventID: asString(json['eventID']),
        externalID: asString(json['externalID']),
        period: asString(json['period']),
        revision: asInt(json['revision']),
        value: asInt(json['value']),
        complete: asBool(json['complete']),
        state: asString(json['state']),
      );
}

class ReconcileView {
  const ReconcileView({
    required this.expected,
    required this.received,
    required this.isolated,
    required this.accepted,
    required this.current,
    required this.missing,
    required this.total,
  });
  final int expected;
  final int received;
  final int isolated;
  final int accepted;
  final int current;
  final int missing;
  final int total;
  factory ReconcileView.fromJson(Map<String, dynamic> json) => ReconcileView(
        expected: asInt(json['expected']),
        received: asInt(json['received']),
        isolated: asInt(json['isolated']),
        accepted: asInt(json['accepted']),
        current: asInt(json['current']),
        missing: asInt(json['missing']),
        total: asInt(json['total']),
      );
}

class MarketSnapshot {
  const MarketSnapshot({
    required this.id,
    required this.orgID,
    required this.lineID,
    required this.region,
    required this.definition,
    required this.period,
    required this.denominatorKnown,
    required this.createdAt,
  });
  final String id;
  final String orgID;
  final String lineID;
  final String region;
  final String definition;
  final String period;
  final bool denominatorKnown;
  final DateTime? createdAt;
  factory MarketSnapshot.fromJson(Map<String, dynamic> json) => MarketSnapshot(
        id: asString(json['id']),
        orgID: asString(json['orgID']),
        lineID: asString(json['lineID']),
        region: asString(json['region']),
        definition: asString(json['definition']),
        period: asString(json['period']),
        denominatorKnown: asBool(json['denominatorKnown']),
        createdAt: asDateTime(json['createdAt']),
      );
}

class MarketRow {
  const MarketRow({
    required this.businessID,
    required this.name,
    required this.leads,
    required this.converted,
    required this.opportunities,
    required this.won,
    required this.lost,
    required this.signed,
    required this.covered,
    required this.liveSites,
    required this.comparison,
  });
  final String businessID;
  final String name;
  final int leads;
  final int converted;
  final int opportunities;
  final int won;
  final int lost;
  final bool signed;
  final bool covered;
  final int liveSites;
  final String comparison;
  factory MarketRow.fromJson(Map<String, dynamic> json) => MarketRow(
        businessID: asString(json['businessID']),
        name: asString(json['name']),
        leads: asInt(json['leads']),
        converted: asInt(json['converted']),
        opportunities: asInt(json['opportunities']),
        won: asInt(json['won']),
        lost: asInt(json['lost']),
        signed: asBool(json['signed']),
        covered: asBool(json['covered']),
        liveSites: asInt(json['liveSites']),
        comparison: asString(json['comparison']),
      );
}

class MarketSummaryView {
  const MarketSummaryView({
    required this.sample,
    required this.signed,
    required this.covered,
    required this.liveSites,
    required this.leads,
    required this.converted,
    required this.won,
    required this.lost,
    this.coverage,
    this.conversion,
    this.winRate,
  });
  final int sample;
  final int signed;
  final int covered;
  final int liveSites;
  final int leads;
  final int converted;
  final int won;
  final int lost;
  final double? coverage;
  final double? conversion;
  final double? winRate;
  factory MarketSummaryView.fromJson(Map<String, dynamic> json) =>
      MarketSummaryView(
        sample: asInt(json['sample']),
        signed: asInt(json['signed']),
        covered: asInt(json['covered']),
        liveSites: asInt(json['liveSites']),
        leads: asInt(json['leads']),
        converted: asInt(json['converted']),
        won: asInt(json['won']),
        lost: asInt(json['lost']),
        coverage: asDoubleOrNull(json['coverage']),
        conversion: asDoubleOrNull(json['conversion']),
        winRate: asDoubleOrNull(json['winRate']),
      );
}

class MarketView {
  const MarketView({
    required this.snapshot,
    required this.rows,
    required this.summary,
  });
  final MarketSnapshot snapshot;
  final ListPage<MarketRow> rows;
  final MarketSummaryView summary;
  factory MarketView.fromJson(Map<String, dynamic> json) => MarketView(
        snapshot: MarketSnapshot.fromJson(asMap(json['snapshot'])),
        rows: ListPage.fromJson(asMap(json['rows']), MarketRow.fromJson),
        summary: MarketSummaryView.fromJson(asMap(json['summary'])),
      );
}
