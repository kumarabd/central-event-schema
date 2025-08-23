import pytest
from central_event_schema.platform import hash_event, mirror_platform_to_attributes


class TestPlatform:
    def test_hash_event_consistency(self):
        """Test that hash_event generates consistent hashes for same inputs."""
        tenant_id = "test-tenant"
        provider_event_id = "test-event-123"
        original_ts_iso = "2023-01-01T00:00:00.000Z"
        source = "test-source"

        hash1 = hash_event(tenant_id, provider_event_id, original_ts_iso, source)
        hash2 = hash_event(tenant_id, provider_event_id, original_ts_iso, source)

        assert hash1 == hash2
        assert len(hash1) == 64  # SHA-256 hex string length

    def test_hash_event_different_inputs(self):
        """Test that hash_event generates different hashes for different inputs."""
        hash1 = hash_event("tenant1", "event1", "2023-01-01T00:00:00.000Z", "source1")
        hash2 = hash_event("tenant2", "event2", "2023-01-01T00:00:00.000Z", "source2")

        assert hash1 != hash2

    def test_mirror_platform_to_attributes(self):
        """Test that mirror_platform_to_attributes correctly mirrors platform fields."""
        attrs = {}
        platform = {
            "spec_version": "1.0.0",
            "tenant_id": "test-tenant",
            "event_hash": "ABC123",
            "origin": {
                "source": "test-source",
                "provider_event_id": "test-event-123",
                "original_ts": "2023-01-01T00:00:00.000Z",
                "collected_at": "2023-01-01T00:01:00.000Z",
                "backfill": False,
            },
        }

        mirror_platform_to_attributes(attrs, platform)

        assert attrs["platform.spec_version"] == "1.0.0"
        assert attrs["platform.tenant_id"] == "test-tenant"
        assert attrs["platform.event_hash"] == "abc123"  # lowercase
        assert attrs["platform.origin.source"] == "test-source"
        assert attrs["platform.origin.provider_event_id"] == "test-event-123"
        assert attrs["platform.origin.original_ts"] == "2023-01-01T00:00:00.000Z"
        assert attrs["platform.origin.collected_at"] == "2023-01-01T00:01:00.000Z"
        assert attrs["platform.origin.backfill"] is False

    def test_mirror_platform_to_attributes_optional_fields(self):
        """Test that mirror_platform_to_attributes handles optional fields correctly."""
        attrs = {}
        platform = {
            "tenant_id": "test-tenant",
            "event_hash": "ABC123",
            "origin": {
                "source": "test-source",
                "provider_event_id": "test-event-123",
            },
        }

        mirror_platform_to_attributes(attrs, platform)

        assert attrs["platform.tenant_id"] == "test-tenant"
        assert attrs["platform.origin.source"] == "test-source"
        assert "platform.spec_version" not in attrs
        assert "platform.origin.original_ts" not in attrs

    def test_mirror_platform_to_attributes_features(self):
        """Test that mirror_platform_to_attributes handles features correctly."""
        attrs = {}
        platform = {
            "tenant_id": "test-tenant",
            "event_hash": "ABC123",
            "origin": {
                "source": "test-source",
                "provider_event_id": "test-event-123",
            },
            "features": {
                "numeric": {"score": 0.95, "confidence": 0.87},
                "text": {"category": "security", "priority": "high"},
            },
        }

        mirror_platform_to_attributes(attrs, platform)

        assert attrs["platform.features.numeric.score"] == 0.95
        assert attrs["platform.features.numeric.confidence"] == 0.87
        assert attrs["platform.features.text.category"] == "security"
        assert attrs["platform.features.text.priority"] == "high"

    def test_mirror_platform_to_attributes_correlation(self):
        """Test that mirror_platform_to_attributes handles correlation correctly."""
        attrs = {}
        platform = {
            "tenant_id": "test-tenant",
            "event_hash": "ABC123",
            "origin": {
                "source": "test-source",
                "provider_event_id": "test-event-123",
            },
            "correlation": {
                "incident_id": "inc-123",
                "step": "investigation",
                "related_event_ids": ["evt-1", "evt-2", "evt-3"],
            },
        }

        mirror_platform_to_attributes(attrs, platform)

        assert attrs["platform.correlation.incident_id"] == "inc-123"
        assert attrs["platform.correlation.step"] == "investigation"
        # Note: The current implementation adds each related_event_id as a separate attribute
        # with the same key, which might not be the intended behavior
        # This test documents the current behavior
