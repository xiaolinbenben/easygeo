import { useCallback, useEffect, useState } from "react";
import { ReloadOutlined } from "@ant-design/icons";
import { Alert, Button, Card, Form, Input, InputNumber, Modal, Table, Tag, Tooltip, Typography } from "antd";
import type { TableColumnsType } from "antd";
import { fetchCampaigns, updateEffect, type Campaign } from "../lib/api";

type EffectValues = {
  ai_view_count: number;
  ai_citation_count: number;
  effect_note?: string;
};

export default function CampaignsPage() {
  const [rows, setRows] = useState<Campaign[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [editing, setEditing] = useState<Campaign | null>(null);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState("");

  const refresh = useCallback(async () => {
    setLoading(true);
    try {
      const result = await fetchCampaigns();
      setRows(result.data.campaigns);
      setError("");
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "订单暂时读不到");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const save = async (values: EffectValues) => {
    if (!editing) {
      return;
    }
    setSaving(true);
    setSaveError("");
    try {
      await updateEffect({
        id: editing.id,
        ai_view_count: values.ai_view_count,
        ai_citation_count: values.ai_citation_count,
        effect_note: values.effect_note ?? "",
      });
      setEditing(null);
      await refresh();
    } catch (caught) {
      setSaveError(caught instanceof Error ? caught.message : "保存失败");
    } finally {
      setSaving(false);
    }
  };

  const columns: TableColumnsType<Campaign> = [
    { title: "提交时间", dataIndex: "created_at", width: 180, render: (value: string) => formatTime(value) },
    {
      title: "产品",
      render: (_, row) => (
        <div style={{ maxWidth: 280 }}>
          <a href={row.product_url} target="_blank" rel="noreferrer">{row.product_name || row.product_url}</a>
          <div style={{ color: "#64748b" }}>{row.industry || "未填行业"} · {row.market_text}</div>
          {row.supplement && <div style={{ color: "#64748b" }}>补充：{row.supplement}</div>}
          <div style={{ color: "#64748b" }}>{row.contact_text || "未留联系方式"}</div>
        </div>
      ),
    },
    { title: "套餐", dataIndex: "plan_name", width: 140 },
    { title: "金额", dataIndex: "amount_text", width: 90, render: (value: string) => `¥${value}` },
    {
      title: "状态",
      dataIndex: "status_text",
      width: 160,
      render: (value: string, row) => <Tag color={row.status === "paid" ? "success" : "default"}>{value}</Tag>,
    },
    { title: "AI 查看", dataIndex: "ai_view_count", width: 100 },
    { title: "AI 引用", dataIndex: "ai_citation_count", width: 100 },
    {
      title: "效果链接",
      width: 110,
      render: (_, row) => <a href={row.effect_url || row.effect_path} target="_blank" rel="noreferrer">查看</a>,
    },
    {
      title: "操作",
      width: 120,
      render: (_, row) => row.status === "paid" ? (
        <Button type="link" onClick={() => { setSaveError(""); setEditing(row); }}>录入效果</Button>
      ) : (
        <Tooltip title="付款后才能录入">
          <Button type="link" disabled>录入效果</Button>
        </Tooltip>
      ),
    },
  ];

  return (
    <div className="overview-page">
      <div className="overview-heading">
        <div>
          <Typography.Text className="eyebrow">EASYGEO / ORDERS</Typography.Text>
          <Typography.Title level={2}>GEO 订单</Typography.Title>
          <Typography.Paragraph type="secondary">付款成功后在这里做人工 GEO。把被 AI 查看和引用的次数填进去，用户的效果链接会显示这些数字。最近 100 条。</Typography.Paragraph>
        </div>
        <Button icon={<ReloadOutlined />} onClick={() => void refresh()} loading={loading}>刷新</Button>
      </div>
      {error && <Alert type="warning" showIcon message={error} style={{ marginBottom: 16 }} />}
      <Card>
        <Table rowKey="id" columns={columns} dataSource={rows} loading={loading} pagination={false} scroll={{ x: 1100 }} locale={{ emptyText: "还没有 GEO 订单" }} />
      </Card>
      <Modal
        title="录入 GEO 效果"
        open={editing !== null}
        onCancel={() => setEditing(null)}
        footer={null}
        destroyOnClose
      >
        {editing && (
          <Form<EffectValues>
            key={editing.id}
            layout="vertical"
            initialValues={{
              ai_view_count: editing.ai_view_count,
              ai_citation_count: editing.ai_citation_count,
              effect_note: editing.effect_note,
            }}
            onFinish={(values) => void save(values)}
          >
            <Form.Item label="被 AI 查看" name="ai_view_count" rules={[{ required: true, message: "请填写被 AI 查看的次数" }]}>
              <InputNumber min={0} max={1000000000} precision={0} style={{ width: "100%" }} />
            </Form.Item>
            <Form.Item label="被 AI 引用" name="ai_citation_count" rules={[{ required: true, message: "请填写被 AI 引用的次数" }]}>
              <InputNumber min={0} max={1000000000} precision={0} style={{ width: "100%" }} />
            </Form.Item>
            <Form.Item label="运营说明" name="effect_note" extra="选填，会显示在用户的效果页上。">
              <Input.TextArea rows={4} maxLength={500} showCount />
            </Form.Item>
            {saveError && <Alert type="error" showIcon message={saveError} style={{ marginBottom: 16 }} />}
            <Button type="primary" htmlType="submit" loading={saving}>保存</Button>
          </Form>
        )}
      </Modal>
    </div>
  );
}

function formatTime(value?: string) {
  if (!value) {
    return "—";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "—";
  }
  return date.toLocaleString("zh-CN", { timeZone: "Asia/Shanghai", hour12: false });
}
