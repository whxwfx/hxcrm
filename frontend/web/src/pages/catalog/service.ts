import { request } from '@umijs/max';
import type { ApiEnvelope } from '@/services/api';

export type CatalogEntry = {
  id: string;
  title: string;
};

export async function fetchCatalogEntry(id: string) {
  return request<ApiEnvelope<CatalogEntry>>('/api/v1/catalog-entry', {
    method: 'GET',
    params: { id },
  });
}
