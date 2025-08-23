import hashlib


def hash_event(
    tenant_id: str, provider_event_id: str, original_ts_iso: str, source: str
) -> str:
    s = f"{tenant_id}|{provider_event_id}|{original_ts_iso}|{source}".encode("utf-8")
    return hashlib.sha256(s).hexdigest()


def mirror_platform_to_attributes(attrs: dict, platform: dict):
    def put(k, v):
        attrs[k] = v

    if platform.get("spec_version"):
        put("platform.spec_version", platform["spec_version"])
    put("platform.tenant_id", platform["tenant_id"])
    put("platform.event_hash", platform["event_hash"].lower())
    origin = platform.get("origin", {})
    if origin.get("source"):
        put("platform.origin.source", origin["source"])
    if origin.get("provider_event_id"):
        put("platform.origin.provider_event_id", origin["provider_event_id"])
    if origin.get("original_ts"):
        put("platform.origin.original_ts", origin["original_ts"])
    if origin.get("collected_at"):
        put("platform.origin.collected_at", origin["collected_at"])
    if "backfill" in origin:
        put("platform.origin.backfill", bool(origin["backfill"]))
    pipeline = platform.get("pipeline", {})
    if pipeline.get("stage"):
        put("platform.pipeline.stage", pipeline["stage"])
    for m in pipeline.get("missing_enrichers", []) or []:
        put("platform.pipeline.missing_enrichers", m)
    for t in pipeline.get("tags", []) or []:
        put("platform.pipeline.tags", t)
    for k, v in (platform.get("features", {}).get("numeric", {}) or {}).items():
        put(f"platform.features.numeric.{k}", float(v))
    for k, v in (platform.get("features", {}).get("text", {}) or {}).items():
        put(f"platform.features.text.{k}", str(v))
    corr = platform.get("correlation", {})
    if corr.get("incident_id"):
        put("platform.correlation.incident_id", corr["incident_id"])
    if corr.get("step"):
        put("platform.correlation.step", corr["step"])
    for rid in corr.get("related_event_ids", []) or []:
        put("platform.correlation.related_event_ids", rid)
