export type ListPage<T> = {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
  isHasMore: boolean;
  isHasPrev: boolean;
};

import { maxPageSize } from './contract';

type FormatMessage = (
  descriptor: { id: string; defaultMessage: string },
  values?: Record<string, string | number>,
) => string;

export function listPagination(formatMessage: FormatMessage, pageSize = 10) {
  return {
    defaultPageSize: pageSize,
    pageSizeOptions: [10, 20, 50, maxPageSize],
    showSizeChanger: true,
    showTotal: (total: number, range: [number, number]) =>
      formatMessage(
        {
          id: 'pages.api.pageRange',
          defaultMessage: '第 {start}-{end} 条/总共 {total} 条',
        },
        { start: range[0], end: range[1], total },
      ),
  };
}

export function tablePage<T>(page?: ListPage<T>) {
  const items = page?.items ?? [];
  const current = page?.page && page.page > 0 ? page.page : 1;
  const size = page?.pageSize && page.pageSize > 0 ? page.pageSize : 10;
  const total = page?.isHasMore
    ? current * size + 1
    : Math.max(0, current - 1) * size + items.length;
  return {
    data: items,
    success: true,
    total,
  };
}
