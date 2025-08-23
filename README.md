# central-event-schema

**Event schema & SDKs for an OTLP + ECS + CES v1 (platform) hybrid.**

- **OTLP (OpenTelemetry Logs)**: transport & envelope (`Resource`, `LogRecord`, trace/span, severity).
- **ECS (Elastic Common Schema)**: domain attributes (e.g., `event.*`, `user.*`, `kubernetes.*`, `source.*`).
- **CES v1 / platform namespace**: your operational controls under `platform.*` (tenant, event_hash, origin, pipeline, features, correlation).

## Quick start
- Protobufs live in `proto/`; codegen goes to `gen/` via **Buf**.
- SDK stubs in `packages/go`, `packages/ts`, `packages/py`.

```bash
# from repo root
buf mod update
buf generate

# Go
(cd packages/go/eventkit && go mod tidy)

# TypeScript
(cd packages/ts/eventkit && npm i)

# Python
(cd packages/py/eventkit && pip install -e .)
```

## Design rules

Put stable runtime identity in OTel Resource (e.g., service.name, cloud.*, k8s.*).

Put per-event details in ECS attributes on LogRecord (e.g., event.*, user.*).

Put platform control & EPC outputs under platform.* in attributes and typed Platform message.
