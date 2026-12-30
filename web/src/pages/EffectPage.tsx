import { useEffect, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { fetchCampaign, saveContact, type Campaign } from "../lib/api";

export default function EffectPage({ code }: { code: string | null }) {
  const [campaign, setCampaign] = useState<Campaign | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [contactType, setContactType] = useState("email");
  const [contactValue, setContactValue] = useState("");
  const [contactError, setContactError] = useState("");
  const [savingContact, setSavingContact] = useState(false);

  useEffect(() => {
    document.title = "GEO 效果 · EasyGEO";
    if (!code) {
      setLoading(false);
      setError("找不到这条 GEO 记录");
      return;
    }
    let cancelled = false;
    setLoading(true);
    void fetchCampaign(code)
      .then((result) => {
        if (!cancelled) {
          setCampaign(result.data);
          if (result.data.contact_type) {
            setContactType(result.data.contact_type);
          }
          setContactValue(result.data.contact_value);
          setError("");
        }
      })
      .catch((caught: unknown) => {
        if (!cancelled) {
          setCampaign(null);
          setError(caught instanceof Error ? caught.message : "找不到这条 GEO 记录");
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [code]);

  const link = campaign ? `${window.location.origin}/effect/${campaign.public_code}` : "";

  return (
    <main className="min-h-screen bg-background text-foreground">
      <div className="mx-auto flex min-h-screen max-w-3xl flex-col items-center justify-center px-4 py-12 text-center sm:px-6">
        <Badge variant="secondary">效果链接</Badge>
        <h1 className="mt-6 text-4xl font-bold uppercase leading-none sm:text-6xl">GEO 效果</h1>
        <p className="mt-6 text-base font-medium leading-7">这条链接用来查看产品被多少 AI 查看过、被多少 AI 引用过。前期数据由人工更新。</p>

        {loading && <p className="mt-10 text-sm font-bold uppercase">正在读取…</p>}
        {!loading && error && (
          <Card className="mt-10 w-full">
            <CardContent className="space-y-4 bg-accent p-6">
              <p className="font-bold">{error}</p>
              <Button asChild>
                <a href="/">返回首页</a>
              </Button>
            </CardContent>
          </Card>
        )}
        {!loading && campaign && (
          <div className="mt-8 w-full space-y-4 text-left">
            <div className="space-y-2">
              <Label htmlFor="effect-link">查看链接</Label>
              <div className="flex flex-col gap-3 sm:flex-row">
                <Input id="effect-link" readOnly value={link} />
                <Button type="button" variant="outline" onClick={() => {
                  if (!navigator.clipboard) {
                    return;
                  }
                  void navigator.clipboard.writeText(link).catch(() => undefined);
                }}>复制</Button>
              </div>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <Metric label="被 AI 查看" value={campaign.ai_view_count} tone="bg-primary" />
              <Metric label="被 AI 引用" value={campaign.ai_citation_count} tone="bg-secondary" />
            </div>
            {campaign.status === "paid" && (
              <Card>
                <CardHeader>
                  <CardTitle>联系方式</CardTitle>
                </CardHeader>
                <CardContent className="space-y-4 p-6">
                  <p className="text-sm font-medium">付款已完成。留下邮箱或电话，方便我们同步 GEO 效果。</p>
                  <div className="grid gap-4 sm:grid-cols-[10rem_1fr]">
                    <Select value={contactType} onValueChange={setContactType}>
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="email">邮箱</SelectItem>
                        <SelectItem value="phone">电话</SelectItem>
                      </SelectContent>
                    </Select>
                    <Input
                      type={contactType === "phone" ? "tel" : "email"}
                      placeholder={contactType === "phone" ? "手机号" : "name@example.com"}
                      value={contactValue}
                      onChange={(event) => setContactValue(event.target.value)}
                    />
                  </div>
                  {contactError && <p className="text-sm font-bold text-destructive">{contactError}</p>}
                  <Button type="button" disabled={savingContact} onClick={() => {
                    setSavingContact(true);
                    setContactError("");
                    void saveContact(campaign.public_code, contactType, contactValue)
                      .then((result) => setCampaign(result.data))
                      .catch((caught: unknown) => setContactError(caught instanceof Error ? caught.message : "保存失败"))
                      .finally(() => setSavingContact(false));
                  }}>{savingContact ? "保存中…" : "保存联系方式"}</Button>
                  {campaign.contact_text && <p className="text-sm font-bold">已保存：{campaign.contact_text}</p>}
                </CardContent>
              </Card>
            )}
            <Card>
              <CardHeader className="flex-row items-center justify-between gap-3 space-y-0">
                <CardTitle>运营说明</CardTitle>
                <Badge variant={campaign.status === "paid" ? "success" : "warning"}>{campaign.status_text}</Badge>
              </CardHeader>
              <CardContent className="space-y-4 p-6">
                <p className="whitespace-pre-wrap text-sm font-medium leading-7">
                  {campaign.effect_note || (campaign.status === "paid" ? "已付款，正在由人工做 GEO。查看和引用数据会在运营后更新。" : "完成支付宝付款后开始运营。如果刚刚支付，可以刷新此页。")}
                </p>
                <Button type="button" variant="outline" onClick={() => window.location.reload()}>刷新</Button>
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle>产品</CardTitle>
              </CardHeader>
              <CardContent className="p-6">
                <dl className="space-y-3 text-sm font-medium">
                  <Info label="名称" value={campaign.product_name || "未填写"} />
                  <Info label="链接" value={campaign.product_url} href={campaign.product_url} />
                  <Info label="行业" value={campaign.industry || "未填写"} />
                  <Info label="市场" value={campaign.market_text} />
                  <Info label="补充" value={campaign.supplement || "未填写"} />
                  <Info label="套餐" value={campaign.plan_name || "—"} />
                </dl>
              </CardContent>
            </Card>
          </div>
        )}
      </div>
    </main>
  );
}

function Metric({ label, value, tone }: { label: string; value: number; tone: string }) {
  return (
    <Card>
      <CardContent className={`p-6 ${tone}`}>
        <p className="text-sm font-bold uppercase">{label}</p>
        <p className="mt-3 font-mono text-5xl font-bold">{value}</p>
      </CardContent>
    </Card>
  );
}

function Info({ label, value, href }: { label: string; value: string; href?: string }) {
  return (
    <div className="grid gap-1 border-b-3 border-foreground pb-3 sm:grid-cols-[6rem_1fr]">
      <dt className="font-bold uppercase">{label}</dt>
      <dd className="min-w-0 break-all">
        {href ? <a className="underline underline-offset-4" href={href} target="_blank" rel="noreferrer">{value}</a> : value}
      </dd>
    </div>
  );
}
