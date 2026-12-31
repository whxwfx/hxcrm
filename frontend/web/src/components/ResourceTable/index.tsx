import {
  type ActionType,
  PageContainer,
  type ProColumns,
  ProTable,
} from '@ant-design/pro-components';
import { useIntl } from '@umijs/max';
import type { TableProps } from 'antd';
import { listPagination } from '@/utils/page';

type ResourceTableProps<T extends object> = {
  rowKey: string | ((row: T) => string);
  columns: ProColumns<T>[];
  load: () => Promise<T[]>;
  actionRef?: React.Ref<ActionType | undefined>;
  toolBarRender?: () => React.ReactNode[];
  expandable?: TableProps<T>['expandable'];
};

export function ResourceTable<T extends object>({
  rowKey,
  columns,
  load,
  actionRef,
  toolBarRender,
  expandable,
}: ResourceTableProps<T>) {
  const { formatMessage } = useIntl();
  return (
    <PageContainer>
      <ProTable<T>
        actionRef={actionRef}
        rowKey={rowKey}
        search={false}
        columns={columns}
        toolBarRender={toolBarRender}
        expandable={expandable}
        pagination={listPagination(formatMessage)}
        request={async () => {
          const data = await load();
          return { data, success: true, total: data.length };
        }}
      />
    </PageContainer>
  );
}
