package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	eventkitv1 "github.com/kumarabd/central-event-schema/gen/go/proto/eventkit/v1"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/plog"
)

// HashEvent generates the deterministic platform.event_hash (lowercase hex).
func HashEvent(tenantID, providerEventID, originalTsRFC3339Nano, source string) string {
	sum := sha256.Sum256([]byte(tenantID + "|" + providerEventID + "|" + originalTsRFC3339Nano + "|" + source))
	return hex.EncodeToString(sum[:])
}

// MirrorPlatformToAttributes writes Platform fields into LogRecord attributes under platform.*
func MirrorPlatformToAttributes(lr *plog.LogRecord, p *eventkitv1.Platform) {
	attrs := lr.Attributes()
	put := func(k, v string) { attrs.PutStr(k, v) }

	if p.GetSpecVersion() != "" {
		put("platform.spec_version", p.GetSpecVersion())
	}
	if p.GetTenantId() != "" {
		put("platform.tenant_id", p.GetTenantId())
	}
	if p.GetEventHash() != "" {
		put("platform.event_hash", strings.ToLower(p.GetEventHash()))
	}

	if o := p.GetOrigin(); o != nil {
		if o.GetSource() != "" {
			put("platform.origin.source", o.GetSource())
		}
		if o.GetProviderEventId() != "" {
			put("platform.origin.provider_event_id", o.GetProviderEventId())
		}
		if o.GetOriginalTs().AsTime().UnixNano() > 0 {
			put("platform.origin.original_ts", o.GetOriginalTs().AsTime().UTC().Format("2006-01-02T15:04:05.999999999Z07:00"))
		}
		if o.GetCollectedAt().AsTime().UnixNano() > 0 {
			put("platform.origin.collected_at", o.GetCollectedAt().AsTime().UTC().Format("2006-01-02T15:04:05.999999999Z07:00"))
		}
		attrs.PutBool("platform.origin.backfill", o.GetBackfill())
	}

	if pipe := p.GetPipeline(); pipe != nil {
		if pipe.GetStage() != "" {
			put("platform.pipeline.stage", pipe.GetStage())
		}
		for _, m := range pipe.GetMissingEnrichers() {
			attrs.PutStr("platform.pipeline.missing_enrichers", m)
		}
		for _, t := range pipe.GetTags() {
			attrs.PutStr("platform.pipeline.tags", t)
		}
	}

	if f := p.GetFeatures(); f != nil {
		for k, v := range f.GetNumeric() {
			attrs.PutDouble("platform.features.numeric."+k, v)
		}
		for k, v := range f.GetText() {
			attrs.PutStr("platform.features.text."+k, v)
		}
	}

	if c := p.GetCorrelation(); c != nil {
		if c.GetIncidentId() != "" {
			put("platform.correlation.incident_id", c.GetIncidentId())
		}
		if c.GetStep() != "" {
			put("platform.correlation.step", c.GetStep())
		}
		for _, id := range c.GetRelatedEventIds() {
			attrs.PutStr("platform.correlation.related_event_ids", id)
		}
	}
}

// NewLogRecord returns a minimal OTLP LogRecord with timestamp/severity; caller adds ECS attrs.
func NewLogRecord(tsUnixNano uint64, severityText string) plog.LogRecord {
	lr := plog.NewLogRecord()
	lr.SetTimestamp(pcommon.Timestamp(tsUnixNano))
	lr.SetSeverityText(severityText)
	return lr
}
