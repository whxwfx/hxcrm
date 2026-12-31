import type { ApiEnvelope } from '@/services/api';
import { authenticatedRequest as request } from '@/services/session';

export type EventHealth = {
  healthy: boolean;
  running: boolean;
  lastError?: string;
  checkedAt: string;
};

export type EventRecord = {
  at: string;
  event: string;
  requestID: string;
  executionID?: string;
  outcome: string;
  durationMs: number;
};

export type EventStats = {
  published: number;
  consumed: number;
  failed: number;
  pending: number | null;
  recent: EventRecord[];
  subscribers: number;
};

export async function fetchEventHealth() {
  return request<ApiEnvelope<EventHealth>>('/api/v1/events/health', {
    method: 'GET',
  });
}

export async function fetchEventStats() {
  return request<ApiEnvelope<EventStats>>('/api/v1/events/stats', {
    method: 'GET',
  });
}
