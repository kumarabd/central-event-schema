import { hashEvent, mirrorPlatformToAttributes, Attrs } from './platform';

describe('Platform', () => {
  describe('hashEvent', () => {
    it('should generate consistent hash for same inputs', () => {
      const tenantId = 'test-tenant';
      const providerEventId = 'test-event-123';
      const originalTsISO = '2023-01-01T00:00:00.000Z';
      const source = 'test-source';

      const hash1 = hashEvent(tenantId, providerEventId, originalTsISO, source);
      const hash2 = hashEvent(tenantId, providerEventId, originalTsISO, source);

      expect(hash1).toBe(hash2);
      expect(hash1).toHaveLength(64); // SHA-256 hex string length
    });

    it('should generate different hashes for different inputs', () => {
      const hash1 = hashEvent('tenant1', 'event1', '2023-01-01T00:00:00.000Z', 'source1');
      const hash2 = hashEvent('tenant2', 'event2', '2023-01-01T00:00:00.000Z', 'source2');

      expect(hash1).not.toBe(hash2);
    });
  });

  describe('mirrorPlatformToAttributes', () => {
    it('should mirror platform fields to attributes', () => {
      const attrs: Attrs = {};
      const platform = {
        spec_version: '1.0.0',
        tenant_id: 'test-tenant',
        event_hash: 'ABC123',
        origin: {
          source: 'test-source',
          provider_event_id: 'test-event-123',
          original_ts: '2023-01-01T00:00:00.000Z',
          collected_at: '2023-01-01T00:01:00.000Z',
          backfill: false,
        },
      };

      mirrorPlatformToAttributes(attrs, platform);

      expect(attrs['platform.spec_version']).toBe('1.0.0');
      expect(attrs['platform.tenant_id']).toBe('test-tenant');
      expect(attrs['platform.event_hash']).toBe('abc123'); // lowercase
      expect(attrs['platform.origin.source']).toBe('test-source');
      expect(attrs['platform.origin.provider_event_id']).toBe('test-event-123');
      expect(attrs['platform.origin.original_ts']).toBe('2023-01-01T00:00:00.000Z');
      expect(attrs['platform.origin.collected_at']).toBe('2023-01-01T00:01:00.000Z');
      expect(attrs['platform.origin.backfill']).toBe(false);
    });

    it('should handle optional fields', () => {
      const attrs: Attrs = {};
      const platform = {
        tenant_id: 'test-tenant',
        event_hash: 'ABC123',
        origin: {
          source: 'test-source',
          provider_event_id: 'test-event-123',
        },
      };

      mirrorPlatformToAttributes(attrs, platform);

      expect(attrs['platform.tenant_id']).toBe('test-tenant');
      expect(attrs['platform.origin.source']).toBe('test-source');
      expect(attrs['platform.spec_version']).toBeUndefined();
      expect(attrs['platform.origin.original_ts']).toBeUndefined();
    });
  });
});
