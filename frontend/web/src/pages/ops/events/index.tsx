import { PageContainer, ProTable } from '@ant-design/pro-components';
import { useIntl, useRequest } from '@umijs/max';
import { Card, Descriptions, Statistic, Tag } from 'antd';
import { fetchEventHealth, fetchEventStats, type EventRecord } from './service';

const EventsPage: React.FC = () => {
  const { formatMessage } = useIntl();
  const text = (id: string, fallback: string) =>
    formatMessage({ id, defaultMessage: fallback });
  const health = useRequest(fetchEventHealth);
  const stats = useRequest(fetchEventStats);

  return (
    <PageContainer title={text('pages.ops.events', '事件中心')}>
      <Card className="mb-4">
        <Descriptions column={3}>
          <Descriptions.Item label={text('pages.ops.health', '健康')}>
            <Tag color={health.data?.healthy ? 'success' : 'error'}>
              {health.data?.healthy
                ? text('pages.ops.healthy', '正常')
                : text('pages.ops.unhealthy', '异常')}
            </Tag>
          </Descriptions.Item>
          <Descriptions.Item label={text('pages.ops.running', '运行中')}>
            {health.data?.running ? text('pages.ops.yes', '是') : text('pages.ops.no', '否')}
          </Descriptions.Item>
          <Descriptions.Item label={text('pages.ops.subscribers', '订阅数')}>
            {stats.data?.subscribers ?? '-'}
          </Descriptions.Item>
        </Descriptions>
        <div className="mt-4 flex gap-8">
          <Statistic title={text('pages.ops.published', '已发布')} value={stats.data?.published ?? 0} />
          <Statistic title={text('pages.ops.consumed', '已消费')} value={stats.data?.consumed ?? 0} />
          <Statistic title={text('pages.ops.failed', '失败')} value={stats.data?.failed ?? 0} />
        </div>
      </Card>
      <ProTable<EventRecord>
        rowKey={(row) => `${row.at}-${row.event}-${row.requestID}`}
        search={false}
        pagination={false}
        dataSource={stats.data?.recent ?? []}
        columns={[
          { title: text('pages.api.eventTime', '时间'), dataIndex: 'at' },
          { title: text('pages.ops.event', '事件'), dataIndex: 'event' },
          { title: text('pages.ops.outcome', '结果'), dataIndex: 'outcome' },
          { title: 'requestID', dataIndex: 'requestID' },
        ]}
      />
    </PageContainer>
  );
};

export default EventsPage;
