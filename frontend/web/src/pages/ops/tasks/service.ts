import type { ApiEnvelope } from '@/services/api';
import { authenticatedRequest as request } from '@/services/session';
import type { ListPage } from '@/utils/page';

export type ScheduledTask = {
  id: string;
  name: string;
  description: string;
  schedule: string;
  withSeconds: boolean;
  executorType: string;
  executorConfig?: unknown;
  policy?: string;
  retry?: number;
  timeoutSec?: number;
  enabled: boolean;
  lastStart?: string;
  lastEnd?: string;
  nextRun: string;
  success: number;
  failure: number;
  lastError?: string;
  lastCostMs?: number;
  status: string;
  percent?: number;
};

export type TaskMethod = {
  name: string;
  description: string;
};

export type TaskWrite = {
  name?: string;
  schedule: string;
  description?: string;
  withSeconds?: boolean;
  executorType?: string;
  executorConfig?: unknown;
  policy?: string;
  retry?: number;
  timeoutSec?: number;
  enabled?: boolean;
};

export type TaskList = {
  items: ScheduledTask[];
  total: number;
  page: number;
  isHasMore: boolean;
  isHasPrev: boolean;
  pageSize: number;
};

export async function listTasks(params: {
  page?: number;
  pageSize?: number;
  taskName?: string;
  executorType?: string;
  enabled?: boolean;
}) {
  return request<ApiEnvelope<TaskList>>('/api/v1/tasks', {
    method: 'GET',
    params,
  });
}

export async function setTaskEnabled(id: string, enabled: boolean) {
  return request<ApiEnvelope<boolean>>(`/api/v1/tasks/${id}/enabled`, {
    method: 'PUT',
    params: { enabled },
  });
}

export async function triggerTask(id: string) {
  return request<ApiEnvelope<{ logId: string }>>(
    `/api/v1/tasks/${id}/trigger`,
    { method: 'POST' },
  );
}

export async function getTask(id: string) {
  return request<ApiEnvelope<ScheduledTask>>(`/api/v1/tasks/${id}`, {
    method: 'GET',
  });
}

export async function listTaskMethods() {
  return request<ApiEnvelope<TaskMethod[]>>('/api/v1/tasks/methods', {
    method: 'GET',
  });
}

export async function createTask(body: TaskWrite & { name: string }) {
  return request<ApiEnvelope<ScheduledTask>>('/api/v1/tasks', {
    method: 'POST',
    data: body,
  });
}

export async function updateTask(id: string, body: TaskWrite) {
  return request<ApiEnvelope<ScheduledTask>>(`/api/v1/tasks/${id}`, {
    method: 'PUT',
    data: body,
  });
}

export async function deleteTask(id: string) {
  return request<ApiEnvelope<boolean>>(`/api/v1/tasks/${id}`, {
    method: 'DELETE',
  });
}

export type RunAttempt = {
  durationMs: number;
  reason?: string;
};

export type TaskRun = {
  executionID: string;
  taskName: string;
  trigger: string;
  executorType: string;
  status: string;
  statusLabel?: string;
  reason?: string;
  startedAt: string;
  finishedAt: string;
  durationMs: number;
  attempts: RunAttempt[];
};

export type RunStats = {
  total: number;
  failed: number;
  retries: number;
  maxMs: number;
  averageMs: number;
};

export type RunQuery = {
  page?: number;
  pageSize?: number;
  from?: string;
  until?: string;
  taskName?: string;
  status?: string;
  executionID?: string;
};

export async function listTaskRuns(_params: RunQuery) {
  return {
    code: 200,
    message: 'ok',
    data: {
      items: [],
      total: 0,
      page: 1,
      pageSize: 20,
      isHasMore: false,
      isHasPrev: false,
    },
  } as ApiEnvelope<ListPage<TaskRun>>;
}

export async function fetchRunStats(_params: RunQuery) {
  return {
    code: 200,
    message: 'ok',
    data: { total: 0, failed: 0, retries: 0, maxMs: 0, averageMs: 0 },
  } as ApiEnvelope<RunStats>;
}
