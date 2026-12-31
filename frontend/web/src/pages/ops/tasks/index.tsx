import type { ActionType, ProColumns } from '@ant-design/pro-components';
import {
  PageContainer,
  ProForm,
  ProFormDependency,
  ProFormDigit,
  ProFormSelect,
  ProFormSwitch,
  ProFormText,
  ProFormTextArea,
  ProTable,
} from '@ant-design/pro-components';
import { history, useAccess, useIntl, useLocation } from '@umijs/max';
import {
  App,
  Button,
  Card,
  Descriptions,
  Flex,
  Modal,
  Popconfirm,
  Statistic,
  Tag,
  theme,
} from 'antd';
import dayjs from 'dayjs';
import { useRef, useState } from 'react';
import { listPagination, tablePage } from '@/utils/page';
import {
  createTask,
  deleteTask,
  fetchRunStats,
  getTask,
  listTaskMethods,
  listTaskRuns,
  listTasks,
  type RunStats,
  type ScheduledTask,
  setTaskEnabled,
  type TaskMethod,
  type TaskRun,
  triggerTask,
  updateTask,
} from './service';

function iso(value: unknown) {
  if (value == null || value === '') return undefined;
  const parsed = dayjs(value as string);
  return parsed.isValid() ? parsed.toISOString() : undefined;
}

const TaskHistory: React.FC = () => {
  const { formatMessage } = useIntl();
  const { token } = theme.useToken();
  const [stats, setStats] = useState<RunStats>();
  const text = (id: string, fallback: string) =>
    formatMessage({ id, defaultMessage: fallback });

  const columns: ProColumns<TaskRun>[] = [
    {
      title: text('pages.history.taskName', '任务'),
      dataIndex: 'taskName',
    },
    {
      title: text('pages.history.status', '结果'),
      dataIndex: 'status',
      valueType: 'select',
      valueEnum: {
        success: { text: text('pages.history.success', '成功') },
        failed: { text: text('pages.history.failedStatus', '失败') },
      },
      render: (_, row) => (
        <Tag color={row.status === 'success' ? 'success' : 'error'}>
          {row.statusLabel ||
            (row.status === 'success'
              ? text('pages.history.success', '成功')
              : text('pages.history.failedStatus', '失败'))}
        </Tag>
      ),
    },
    {
      title: text('pages.history.trigger', '触发方式'),
      dataIndex: 'trigger',
      search: false,
    },
    {
      title: text('pages.api.executorType', '执行器'),
      dataIndex: 'executorType',
      search: false,
    },
    {
      title: text('pages.history.startedAt', '开始时间'),
      dataIndex: 'startedAt',
      valueType: 'dateTime',
      search: false,
    },
    {
      title: text('pages.history.finishedAt', '结束时间'),
      dataIndex: 'finishedAt',
      valueType: 'dateTime',
      search: false,
    },
    {
      title: text('pages.api.eventDuration', '耗时（毫秒）'),
      dataIndex: 'durationMs',
      search: false,
    },
    {
      title: text('pages.history.attempts', '尝试'),
      dataIndex: 'attempts',
      search: false,
      render: (_, row) => row.attempts?.length ?? 0,
    },
    {
      title: text('pages.api.reason', '原因'),
      dataIndex: 'reason',
      search: false,
      ellipsis: true,
      render: (_, row) => row.reason || '-',
    },
    {
      title: text('pages.history.executionID', '执行号'),
      dataIndex: 'executionID',
      ellipsis: true,
    },
    {
      title: text('pages.history.from', '开始时间'),
      dataIndex: 'from',
      valueType: 'dateTime',
      hideInTable: true,
    },
    {
      title: text('pages.history.until', '结束时间'),
      dataIndex: 'until',
      valueType: 'dateTime',
      hideInTable: true,
    },
  ];

  return (
    <div className="flex flex-col gap-4">
      <Card>
        <Flex wrap gap="large">
          <Statistic
            title={text('pages.history.total', '执行次数')}
            value={stats?.total ?? '-'}
          />
          <Statistic
            title={text('pages.history.failed', '失败次数')}
            value={stats?.failed ?? '-'}
            valueStyle={
              stats && stats.failed > 0
                ? { color: token.colorError }
                : undefined
            }
          />
          <Statistic
            title={text('pages.history.retries', '重试次数')}
            value={stats?.retries ?? '-'}
          />
          <Statistic
            title={text('pages.history.average', '平均耗时（毫秒）')}
            value={stats ? Number(stats.averageMs.toFixed(1)) : '-'}
          />
          <Statistic
            title={text('pages.history.max', '最长耗时（毫秒）')}
            value={stats?.maxMs ?? '-'}
          />
        </Flex>
      </Card>
      <ProTable<TaskRun>
        rowKey="executionID"
        headerTitle={text('pages.history.runs', '执行历史')}
        columns={columns}
        scroll={{ x: 'max-content' }}
        pagination={listPagination(formatMessage, 20)}
        expandable={{
          rowExpandable: (row) => (row.attempts?.length ?? 0) > 0,
          expandedRowRender: (row) => (
            <Descriptions
              size="small"
              column={1}
              items={(row.attempts ?? []).map((item, index) => ({
                key: String(index),
                label: `#${index + 1}`,
                children: `${item.durationMs} ms${item.reason ? ` · ${item.reason}` : ''}`,
              }))}
            />
          ),
        }}
        request={async (params) => {
          const query = {
            page: params.current,
            pageSize: params.pageSize,
            taskName:
              typeof params.taskName === 'string' ? params.taskName : undefined,
            status:
              typeof params.status === 'string' ? params.status : undefined,
            executionID:
              typeof params.executionID === 'string'
                ? params.executionID
                : undefined,
            from: iso(params.from),
            until: iso(params.until),
          };
          const [runs, summary] = await Promise.all([
            listTaskRuns(query),
            fetchRunStats(query),
          ]);
          setStats(summary.data);
          return tablePage(runs.data);
        }}
      />
    </div>
  );
};

type TaskForm = {
  name?: string;
  schedule: string;
  description?: string;
  withSeconds?: boolean;
  executorType?: string;
  methodName?: string;
  policy: string;
  retry: number;
  timeoutSec: number;
  executorConfig?: string;
  enabled?: boolean;
};

function methodNameOf(config: unknown): string {
  if (!config || typeof config !== 'object') return '';
  const value = (config as { method_name?: unknown }).method_name;
  return typeof value === 'string' ? value : '';
}

function configText(config: unknown): string {
  if (config == null || config === '') return '';
  if (typeof config === 'string') return config;
  return JSON.stringify(config, null, 2);
}

const TasksPage: React.FC = () => {
  const { canWriteTasks } = useAccess();
  const { formatMessage } = useIntl();
  const { message } = App.useApp();
  const actionRef = useRef<ActionType>(undefined);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<ScheduledTask>();
  const [methods, setMethods] = useState<TaskMethod[]>([]);
  const location = useLocation();
  const requested = new URLSearchParams(location.search).get('tab');
  const tab = requested === 'history' ? 'history' : 'schedule';

  const openForm = async (row?: ScheduledTask) => {
    const methodRes = await listTaskMethods();
    setMethods(methodRes.data ?? []);
    if (!row) {
      setEditing(undefined);
      setOpen(true);
      return;
    }
    const detail = await getTask(row.id);
    setEditing(detail.data ?? row);
    setOpen(true);
  };

  const columns: ProColumns<ScheduledTask>[] = [
    {
      title: formatMessage({ id: 'pages.api.name', defaultMessage: '名称' }),
      dataIndex: 'name',
    },
    {
      title: formatMessage({
        id: 'pages.api.schedule',
        defaultMessage: '调度',
      }),
      dataIndex: 'schedule',
      search: false,
    },
    {
      title: formatMessage({
        id: 'pages.api.executorType',
        defaultMessage: '执行器',
      }),
      dataIndex: 'executorType',
      valueType: 'select',
      valueEnum: {
        method: {
          text: formatMessage({
            id: 'pages.api.method',
            defaultMessage: '方法',
          }),
        },
        http: {
          text: formatMessage({
            id: 'pages.api.http',
            defaultMessage: 'HTTP 调用',
          }),
        },
      },
    },
    {
      title: formatMessage({ id: 'pages.api.enabled', defaultMessage: '启用' }),
      dataIndex: 'enabled',
      valueEnum: {
        true: {
          text: formatMessage({ id: 'pages.api.yes', defaultMessage: '是' }),
        },
        false: {
          text: formatMessage({ id: 'pages.api.no', defaultMessage: '否' }),
        },
      },
    },
    {
      title: formatMessage({ id: 'pages.api.status', defaultMessage: '状态' }),
      dataIndex: 'status',
      search: false,
    },
    {
      title: formatMessage({
        id: 'pages.api.nextRun',
        defaultMessage: '下次执行',
      }),
      dataIndex: 'nextRun',
      valueType: 'dateTime',
      search: false,
      render: (dom, row) =>
        !row.nextRun || String(row.nextRun).startsWith('0001') ? '-' : dom,
    },
    {
      title: formatMessage({
        id: 'pages.api.successCount',
        defaultMessage: '成功',
      }),
      dataIndex: 'success',
      search: false,
    },
    {
      title: formatMessage({
        id: 'pages.api.failureCount',
        defaultMessage: '失败',
      }),
      dataIndex: 'failure',
      search: false,
    },
    {
      title: formatMessage({
        id: 'pages.api.percent',
        defaultMessage: '进度',
      }),
      dataIndex: 'percent',
      search: false,
      render: (_, row) => (row.percent ? `${row.percent}%` : '-'),
    },
    {
      title: formatMessage({
        id: 'pages.api.lastError',
        defaultMessage: '最近错误',
      }),
      dataIndex: 'lastError',
      search: false,
      ellipsis: true,
    },
    {
      title: formatMessage({
        id: 'pages.api.operation',
        defaultMessage: '操作',
      }),
      valueType: 'option',
      hideInTable: !canWriteTasks,
      render: (_, row) => [
        <Button key="edit" type="link" onClick={() => void openForm(row)}>
          {formatMessage({ id: 'pages.api.edit', defaultMessage: '编辑' })}
        </Button>,
        <Popconfirm
          key="enabled"
          title={formatMessage({
            id: row.enabled ? 'pages.api.disableTask' : 'pages.api.enableTask',
            defaultMessage: row.enabled ? '停用这个任务？' : '启用这个任务？',
          })}
          onConfirm={async () => {
            await setTaskEnabled(row.id, !row.enabled);
            message.success(
              formatMessage({
                id: 'pages.api.saved',
                defaultMessage: '已保存',
              }),
            );
            actionRef.current?.reload();
          }}
        >
          <Button type="link">
            {formatMessage({
              id: row.enabled ? 'pages.api.disable' : 'pages.api.enable',
              defaultMessage: row.enabled ? '停用' : '启用',
            })}
          </Button>
        </Popconfirm>,
        <Popconfirm
          key="trigger"
          disabled={!row.enabled}
          title={formatMessage({
            id: 'pages.api.triggerTask',
            defaultMessage: '立即执行这个任务？',
          })}
          onConfirm={async () => {
            await triggerTask(row.id);
            message.success(
              formatMessage({
                id: 'pages.api.triggered',
                defaultMessage: '已触发',
              }),
            );
            actionRef.current?.reload();
          }}
        >
          <Button type="link" disabled={!row.enabled}>
            {formatMessage({
              id: 'pages.api.trigger',
              defaultMessage: '执行',
            })}
          </Button>
        </Popconfirm>,
        <Popconfirm
          key="delete"
          title={formatMessage({
            id: 'pages.api.deleteTask',
            defaultMessage: '删除这个任务？',
          })}
          onConfirm={async () => {
            await deleteTask(row.id);
            message.success(
              formatMessage({
                id: 'pages.api.deleted',
                defaultMessage: '已删除',
              }),
            );
            actionRef.current?.reload();
          }}
        >
          <Button type="link" danger>
            {formatMessage({ id: 'pages.api.delete', defaultMessage: '删除' })}
          </Button>
        </Popconfirm>,
      ],
    },
  ];

  return (
    <PageContainer
      tabList={[
        {
          key: 'schedule',
          tab: formatMessage({
            id: 'pages.tasks.schedule',
            defaultMessage: '任务调度',
          }),
        },
        {
          key: 'history',
          tab: formatMessage({
            id: 'pages.tasks.history',
            defaultMessage: '任务历史',
          }),
        },
      ]}
      tabActiveKey={tab}
      onTabChange={(key) => {
        history.replace(`/ops/tasks?tab=${key}`);
      }}
    >
      {tab === 'history' ? (
        <TaskHistory />
      ) : (
        <ProTable<ScheduledTask>
          actionRef={actionRef}
          rowKey="id"
          columns={columns}
          scroll={{ x: 'max-content' }}
          pagination={listPagination(formatMessage)}
          toolBarRender={
            canWriteTasks &&
            (() => [
              <Button
                key="create"
                type="primary"
                onClick={() => void openForm()}
              >
                {formatMessage({
                  id: 'pages.api.createTask',
                  defaultMessage: '新建任务',
                })}
              </Button>,
            ])
          }
          request={async (params) => {
            const enabled =
              params.enabled === true || params.enabled === 'true'
                ? true
                : params.enabled === false || params.enabled === 'false'
                  ? false
                  : undefined;
            const res = await listTasks({
              page: params.current,
              pageSize: params.pageSize,
              taskName:
                typeof params.name === 'string' ? params.name : undefined,
              executorType:
                typeof params.executorType === 'string'
                  ? params.executorType
                  : undefined,
              enabled,
            });
            return { ...tablePage(res.data), success: res.code === 200 };
          }}
        />
      )}
      <Modal
        title={formatMessage({
          id: editing ? 'pages.api.editTask' : 'pages.api.createTask',
          defaultMessage: editing ? '编辑任务' : '新建任务',
        })}
        open={open}
        footer={null}
        destroyOnHidden
        onCancel={() => setOpen(false)}
      >
        <ProForm<TaskForm>
          initialValues={{
            name: editing?.name,
            schedule: editing?.schedule,
            description: editing?.description,
            withSeconds: editing?.withSeconds ?? true,
            executorType: editing?.executorType || 'method',
            methodName: methodNameOf(editing?.executorConfig),
            policy: editing?.policy ?? 'allow',
            retry: editing?.retry ?? 0,
            timeoutSec: editing?.timeoutSec ?? 60,
            executorConfig: configText(
              editing?.executorType === 'method'
                ? (editing.executorConfig as { params?: unknown })?.params
                : editing?.executorConfig,
            ),
            enabled: editing?.enabled ?? false,
          }}
          onFinish={async (values) => {
            const executorType = values.executorType || 'method';
            let executorConfig: unknown;
            try {
              const config = values.executorConfig
                ? JSON.parse(values.executorConfig)
                : {};
              if (
                !config ||
                typeof config !== 'object' ||
                Array.isArray(config)
              )
                throw new Error();
              executorConfig =
                executorType === 'http'
                  ? config
                  : { method_name: values.methodName, params: config };
            } catch {
              message.error(
                formatMessage({
                  id: 'pages.api.invalidJson',
                  defaultMessage: '执行配置不是有效的 JSON',
                }),
              );
              return false;
            }
            const body = {
              schedule: values.schedule,
              description: values.description || '',
              withSeconds: Boolean(values.withSeconds),
              policy: values.policy,
              retry: values.retry,
              timeoutSec: values.timeoutSec,
              executorType,
              executorConfig,
              enabled: Boolean(values.enabled),
            };
            if (editing) {
              await updateTask(editing.id, body);
            } else {
              await createTask({ ...body, name: String(values.name || '') });
            }
            message.success(
              formatMessage({
                id: 'pages.api.saved',
                defaultMessage: '已保存',
              }),
            );
            setOpen(false);
            actionRef.current?.reload();
            return true;
          }}
        >
          {!editing && (
            <ProFormText
              name="name"
              label={formatMessage({
                id: 'pages.api.name',
                defaultMessage: '名称',
              })}
              rules={[{ required: true }]}
            />
          )}
          <ProFormText
            name="schedule"
            label={formatMessage({
              id: 'pages.api.schedule',
              defaultMessage: '调度',
            })}
            rules={[{ required: true }]}
          />
          <ProFormTextArea
            name="description"
            label={formatMessage({
              id: 'pages.api.description',
              defaultMessage: '说明',
            })}
          />
          <ProFormSwitch
            name="withSeconds"
            label={formatMessage({
              id: 'pages.api.withSeconds',
              defaultMessage: '包含秒',
            })}
          />
          <ProFormSelect
            name="executorType"
            label={formatMessage({
              id: 'pages.api.executorType',
              defaultMessage: '执行器',
            })}
            options={[
              {
                value: 'method',
                label: formatMessage({
                  id: 'pages.api.method',
                  defaultMessage: '方法',
                }),
              },
              {
                value: 'http',
                label: formatMessage({
                  id: 'pages.api.http',
                  defaultMessage: 'HTTP 调用',
                }),
              },
            ]}
          />
          <ProFormDependency name={['executorType']}>
            {({ executorType }) => (
              <>
                {executorType !== 'http' && (
                  <ProFormSelect
                    rules={[{ required: true }]}
                    name="methodName"
                    label={formatMessage({
                      id: 'pages.api.methodName',
                      defaultMessage: '方法名',
                    })}
                    options={methods.map((item) => ({
                      value: item.name,
                      label: item.description
                        ? `${item.name} · ${item.description}`
                        : item.name,
                    }))}
                  />
                )}
                <ProFormTextArea
                  name="executorConfig"
                  rules={[{ required: executorType === 'http' }]}
                  placeholder={
                    executorType === 'http'
                      ? '{"url":"https://example.org/hook","method":"POST"}'
                      : '{}'
                  }
                  label={
                    executorType === 'http'
                      ? formatMessage({
                          id: 'pages.api.executorConfig',
                          defaultMessage: 'HTTP 配置（JSON）',
                        })
                      : formatMessage({
                          id: 'pages.api.methodParams',
                          defaultMessage: '方法参数（JSON）',
                        })
                  }
                />
              </>
            )}
          </ProFormDependency>
          <ProFormSelect
            name="policy"
            rules={[{ required: true }]}
            label={formatMessage({
              id: 'pages.api.taskPolicy',
              defaultMessage: '并发策略',
            })}
            options={[
              {
                value: 'allow',
                label: formatMessage({
                  id: 'pages.api.allowConcurrent',
                  defaultMessage: '允许并行',
                }),
              },
              {
                value: 'forbid',
                label: formatMessage({
                  id: 'pages.api.queueConcurrent',
                  defaultMessage: '等待上次执行完成',
                }),
              },
              {
                value: 'skip',
                label: formatMessage({
                  id: 'pages.api.skipConcurrent',
                  defaultMessage: '运行中则跳过',
                }),
              },
            ]}
          />
          <ProFormDigit
            name="retry"
            min={0}
            max={10}
            fieldProps={{ precision: 0 }}
            rules={[{ required: true }]}
            label={formatMessage({
              id: 'pages.api.taskRetry',
              defaultMessage: '失败重试次数',
            })}
          />
          <ProFormDigit
            name="timeoutSec"
            min={1}
            max={86400}
            fieldProps={{ precision: 0 }}
            rules={[{ required: true }]}
            label={formatMessage({
              id: 'pages.api.taskTimeout',
              defaultMessage: '每次执行超时（秒）',
            })}
          />
          <ProFormSwitch
            name="enabled"
            label={formatMessage({
              id: 'pages.api.enabled',
              defaultMessage: '启用',
            })}
          />
        </ProForm>
      </Modal>
    </PageContainer>
  );
};

export default TasksPage;
