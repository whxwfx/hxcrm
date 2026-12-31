import type { RequestOptions } from '@@/plugin-request/request';
import { request } from '@umijs/max';
import type { ApiEnvelope } from './api';

export interface CurrentUser {
  userID: string;
  displayName: string;
  application: string;
  clientID: string;
  authzVersion: number;
  permissions: string[];
}

let pending: Promise<unknown> | undefined;
let generation = 0;

export function statusOf(error: unknown) {
  return (error as { response?: { status?: number } })?.response?.status;
}

function refresh() {
  pending ??= request('/api/v1/sso/refresh', {
    method: 'POST',
    skipErrorHandler: true,
  })
    .then(() => generation++)
    .finally(() => {
      pending = undefined;
    });
  return pending;
}

// 只有鉴权中间件拒绝的请求可重试一次。网络超时、业务错误和强认证要求不重放。
export async function authenticatedRequest<T>(
  path: string,
  options: RequestOptions = {},
): Promise<T> {
  const before = generation;
  try {
    return await request<T>(path, options);
  } catch (error) {
    if (statusOf(error) !== 401) throw error;
    try {
      if (before === generation) await refresh();
      return await request<T>(path, options);
    } catch (failure) {
      if (statusOf(failure) === 401 && path !== '/api/v1/crm/me') {
        window.location.replace('/');
      }
      throw failure;
    }
  }
}

export async function currentUser() {
  const result = await authenticatedRequest<ApiEnvelope<CurrentUser>>(
    '/api/v1/crm/me',
    { skipErrorHandler: true },
  );
  return result.data;
}

export async function logout() {
  try {
    await pending?.catch(() => undefined);
    await request('/api/v1/sso/logout', { method: 'POST' });
    window.location.replace('/');
  } catch (error) {
    if (statusOf(error) === 401) window.location.replace('/');
    else throw error;
  }
}
