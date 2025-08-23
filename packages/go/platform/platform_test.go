package platform

import (
	"testing"
	"time"

	eventkitv1 "github.com/kumarabd/central-event-schema/gen/go/proto/eventkit/v1"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/plog"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestHashEvent(t *testing.T) {
	tenantID := "test-tenant"
	providerEventID := "test-event-123"
	originalTsRFC3339Nano := "2023-01-01T00:00:00.000000000Z"
	source := "test-source"

	hash1 := HashEvent(tenantID, providerEventID, originalTsRFC3339Nano, source)
	hash2 := HashEvent(tenantID, providerEventID, originalTsRFC3339Nano, source)

	if hash1 != hash2 {
		t.Errorf("HashEvent should generate consistent hashes, got %s and %s", hash1, hash2)
	}

	if len(hash1) != 64 {
		t.Errorf("HashEvent should generate 64-character hex string, got length %d", len(hash1))
	}
}

func TestHashEventDifferentInputs(t *testing.T) {
	hash1 := HashEvent("tenant1", "event1", "2023-01-01T00:00:00.000000000Z", "source1")
	hash2 := HashEvent("tenant2", "event2", "2023-01-01T00:00:00.000000000Z", "source2")

	if hash1 == hash2 {
		t.Errorf("HashEvent should generate different hashes for different inputs")
	}
}

func TestMirrorPlatformToAttributes(t *testing.T) {
	lr := plog.NewLogRecord()
	platform := &eventkitv1.Platform{
		SpecVersion: "1.0.0",
		TenantId:    "test-tenant",
		EventHash:   "ABC123",
		Origin: &eventkitv1.PlatformOrigin{
			Source:          "test-source",
			ProviderEventId: "test-event-123",
			OriginalTs:      timestamppb.New(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)),
			CollectedAt:     timestamppb.New(time.Date(2023, 1, 1, 0, 1, 0, 0, time.UTC)),
			Backfill:        false,
		},
	}

	MirrorPlatformToAttributes(&lr, platform)

	attrs := lr.Attributes()

	if val, ok := attrs.Get("platform.spec_version"); !ok || val.Str() != "1.0.0" {
		t.Errorf("Expected platform.spec_version to be '1.0.0', got %v", val.Str())
	}

	if val, ok := attrs.Get("platform.tenant_id"); !ok || val.Str() != "test-tenant" {
		t.Errorf("Expected platform.tenant_id to be 'test-tenant', got %v", val.Str())
	}

	if val, ok := attrs.Get("platform.event_hash"); !ok || val.Str() != "abc123" {
		t.Errorf("Expected platform.event_hash to be 'abc123', got %v", val.Str())
	}

	if val, ok := attrs.Get("platform.origin.source"); !ok || val.Str() != "test-source" {
		t.Errorf("Expected platform.origin.source to be 'test-source', got %v", val.Str())
	}

	if val, ok := attrs.Get("platform.origin.provider_event_id"); !ok || val.Str() != "test-event-123" {
		t.Errorf("Expected platform.origin.provider_event_id to be 'test-event-123', got %v", val.Str())
	}

	if val, ok := attrs.Get("platform.origin.backfill"); !ok || val.Bool() != false {
		t.Errorf("Expected platform.origin.backfill to be false, got %v", val.Bool())
	}
}

func TestNewLogRecord(t *testing.T) {
	ts := uint64(time.Now().UnixNano())
	severityText := "INFO"

	lr := NewLogRecord(ts, severityText)

	if lr.Timestamp() != pcommon.Timestamp(ts) {
		t.Errorf("Expected timestamp to be %d, got %d", ts, lr.Timestamp())
	}

	if lr.SeverityText() != severityText {
		t.Errorf("Expected severity text to be %s, got %s", severityText, lr.SeverityText())
	}
}
