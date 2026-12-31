import { PageContainer } from '@ant-design/pro-components';
import { useIntl } from '@umijs/max';
import { App, Button, Card, Descriptions, Form, Input } from 'antd';
import { useState } from 'react';
import { type CatalogEntry, fetchCatalogEntry } from './service';

const CatalogPage: React.FC = () => {
  const { formatMessage } = useIntl();
  const { message } = App.useApp();
  const [entry, setEntry] = useState<CatalogEntry>();
  const text = (id: string, fallback: string) =>
    formatMessage({ id, defaultMessage: fallback });

  return (
    <PageContainer title={text('pages.catalog.title', '目录示例')}>
      <Card>
        <Form
          layout="inline"
          initialValues={{ id: 'entry-1' }}
          onFinish={async (values: { id: string }) => {
            const res = await fetchCatalogEntry(values.id);
            if (res.code !== 200 || !res.data) {
              message.error(res.message || text('pages.catalog.missing', '未找到已发布条目'));
              setEntry(undefined);
              return;
            }
            setEntry(res.data);
          }}
        >
          <Form.Item
            name="id"
            label={text('pages.catalog.id', '条目 ID')}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit">
              {text('pages.catalog.query', '查询')}
            </Button>
          </Form.Item>
        </Form>
        {entry ? (
          <Descriptions className="mt-4" column={1}>
            <Descriptions.Item label={text('pages.catalog.id', '条目 ID')}>
              {entry.id}
            </Descriptions.Item>
            <Descriptions.Item label={text('pages.catalog.name', '标题')}>
              {entry.title}
            </Descriptions.Item>
          </Descriptions>
        ) : null}
      </Card>
    </PageContainer>
  );
};

export default CatalogPage;
