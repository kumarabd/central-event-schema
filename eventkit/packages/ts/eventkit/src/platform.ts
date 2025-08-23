import { sha256 } from 'js-sha256';

export function hashEvent(tenantId: string, providerEventId: string, originalTsISO: string, source: string): string {
  return sha256(`${tenantId}|${providerEventId}|${originalTsISO}|${source}`);
}

export type Attrs = Record<string, unknown>;

export function mirrorPlatformToAttributes(attrs: Attrs, platform: {
  spec_version?: string;
  tenant_id: string;
  event_hash: string;
  origin: { source: string; provider_event_id: string; original_ts?: string; collected_at?: string; backfill?: boolean; };
  pipeline?: { stage?: string; missing_enrichers?: string[]; tags?: string[]; };
  features?: { numeric?: Record<string, number>; text?: Record<string, string>; };
  correlation?: { incident_id?: string; step?: string; related_event_ids?: string[]; };
}) {
  const put = (k: string, v: unknown) => { attrs[k] = v; };
  if (platform.spec_version) put("platform.spec_version", platform.spec_version);
  put("platform.tenant_id", platform.tenant_id);
  put("platform.event_hash", platform.event_hash.toLowerCase());
  put("platform.origin.source", platform.origin.source);
  put("platform.origin.provider_event_id", platform.origin.provider_event_id);
  if (platform.origin.original_ts) put("platform.origin.original_ts", platform.origin.original_ts);
  if (platform.origin.collected_at) put("platform.origin.collected_at", platform.origin.collected_at);
  if (typeof platform.origin.backfill === 'boolean') put("platform.origin.backfill", platform.origin.backfill);
  if (platform.pipeline?.stage) put("platform.pipeline.stage", platform.pipeline.stage);
  platform.pipeline?.missing_enrichers?.forEach(m => put("platform.pipeline.missing_enrichers", m));
  platform.pipeline?.tags?.forEach(t => put("platform.pipeline.tags", t));
  Object.entries(platform.features?.numeric ?? {}).forEach(([k,v]) => put(`platform.features.numeric.${k}`, v));
  Object.entries(platform.features?.text ?? {}).forEach(([k,v]) => put(`platform.features.text.${k}`, v));
  if (platform.correlation?.incident_id) put("platform.correlation.incident_id", platform.correlation.incident_id);
  if (platform.correlation?.step) put("platform.correlation.step", platform.correlation.step);
  platform.correlation?.related_event_ids?.forEach(id => put("platform.correlation.related_event_ids", id));
}
