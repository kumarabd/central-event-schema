module github.com/kumarabd/central-event-schema/examples/go-ingest-demo

go 1.25.0

require (
	github.com/kumarabd/central-event-schema/gen/go/proto v0.0.0-00010101000000-000000000000
	github.com/kumarabd/central-event-schema/packages/go/eventkit v0.0.0-00010101000000-000000000000
	google.golang.org/protobuf v1.36.8
)

require (
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	go.opentelemetry.io/collector/pdata v1.11.0 // indirect
	go.opentelemetry.io/proto/otlp v1.7.1 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	golang.org/x/net v0.42.0 // indirect
	golang.org/x/sys v0.34.0 // indirect
	golang.org/x/text v0.27.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20250728155136-f173205681a0 // indirect
	google.golang.org/grpc v1.74.2 // indirect
)

replace github.com/kumarabd/central-event-schema/packages/go/eventkit => ../../packages/go/eventkit

replace github.com/kumarabd/central-event-schema/gen/go/proto => ../../gen/go/proto
