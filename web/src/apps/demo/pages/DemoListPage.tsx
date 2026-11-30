import { App, Button, Popconfirm } from 'antd'
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons'
import { ProTable } from '@ant-design/pro-components'
import type { ProColumns } from '@ant-design/pro-components'
import { PageContainer } from '@/shared/ui/PageContainer'
import { EmptyState } from '@/shared/ui/EmptyState'
import { ForbiddenResult } from '@/shared/ui/ForbiddenResult'
import { Access } from '@/shared/access/Access'
import { usePermission } from '@/shared/access/usePermission'

type DemoRow = {
  id: string
  title: string
  remark: string
}

const mockData: DemoRow[] = [
  {
    id: '1',
    title: '首个业务应用切片',
    remark: 'tenant=tenant-demo',
  },
]

export function DemoListPage() {
  const { message } = App.useApp()
  const canRead = usePermission('demo:item:read')

  if (!canRead) {
    return (
      <PageContainer title="Demo · 示例列表">
        <ForbiddenResult subTitle="缺少权限码 demo:item:read" />
      </PageContainer>
    )
  }

  const columns: ProColumns<DemoRow>[] = [
    { title: 'ID', dataIndex: 'id', width: 120 },
    { title: '标题', dataIndex: 'title' },
    { title: '备注', dataIndex: 'remark', ellipsis: true },
    {
      title: '操作',
      valueType: 'option',
      width: 160,
      render: (_, row) => [
        <Access key="edit" code="demo:btn:item:update">
          <a
            onClick={() => void message.info(`编辑 ${row.id} — 功能待接入`)}
          >
            <EditOutlined /> 编辑
          </a>
        </Access>,
        <Access key="delete" code="demo:btn:item:delete">
          <Popconfirm
            title="确认删除？"
            onConfirm={() => void message.info(`删除 ${row.id} — 功能待接入`)}
            okText="删除"
            cancelText="取消"
            okButtonProps={{ danger: true }}
          >
            <a style={{ color: '#ff4d4f' }}>
              <DeleteOutlined /> 删除
            </a>
          </Popconfirm>
        </Access>,
      ],
    },
  ]

  return (
    <PageContainer
      title="Demo · 示例列表"
      description="业务应用示例页，权限码前缀约定 demo:*。"
    >
      <ProTable<DemoRow>
        rowKey="id"
        search={false}
        columns={columns}
        dataSource={mockData}
        pagination={{ pageSize: 10 }}
        locale={{ emptyText: <EmptyState description="暂无示例数据" /> }}
        toolBarRender={() => [
          <Access key="create" code="demo:btn:item:create">
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => void message.info('新建 — 功能待接入')}
            >
              新建
            </Button>
          </Access>,
        ]}
      />
    </PageContainer>
  )
}
