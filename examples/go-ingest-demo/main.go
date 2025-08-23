package main

import (
	"fmt"
	"time"

	eventkitv1 "github.com/kumarabd/central-event-schema/gen/go/proto/eventkit/v1"
	ekplat "github.com/kumarabd/central-event-schema/packages/go/eventkit/platform"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func main() {
	// Build a minimal OTLP LogRecord
	lr := ekplat.NewLogRecord(uint64(time.Now().UnixNano()), "INFO")
	attrs := lr.Attributes()
	// ECS attributes (examples)
	attrs.PutStr("event.kind", "event")
	attrs.PutStr("event.category", "application")
	attrs.PutStr("event.type", "change")
	attrs.PutStr("event.action", "pod_deleted")
	attrs.PutStr("kubernetes.pod.name", "orders-7fdfb5")

	// Platform typed struct + mirror to attributes
	p := &eventkitv1.Platform{
		SpecVersion: "1.0.0",
		TenantId:    "t_acme",
		Origin: &eventkitv1.PlatformOrigin{
			Source:          "adapter.kubernetes",
			ProviderEventId: "k8s-evt-123",
			OriginalTs:      timestamppb.Now(),
			CollectedAt:     timestamppb.Now(),
			Backfill:        false,
		},
	}
	p.EventHash = ekplat.HashEvent(p.TenantId, p.Origin.ProviderEventId, p.Origin.OriginalTs.AsTime().UTC().Format(time.RFC3339Nano), p.Origin.Source)
	ekplat.MirrorPlatformToAttributes(&lr, p)

	// Show a couple fields
	if val, ok := lr.Attributes().Get("event.kind"); ok {
		fmt.Println("event.kind:", val.Str())
	}
	if val, ok := lr.Attributes().Get("platform.event_hash"); ok {
		fmt.Println("platform.event_hash:", val.Str())
	}
}
