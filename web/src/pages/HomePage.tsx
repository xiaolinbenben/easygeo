import { useEffect, useState, type FormEvent } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { cn } from "@/lib/utils";
import { createCampaign, fetchPlans, type Plan } from "../lib/api";

export default function HomePage() {
  const [productURL, setProductURL] = useState("");
  const [productName, setProductName] = useState("");
  const [industry, setIndustry] = useState("");
  const [market, setMarket] = useState("");
  const [supplement, setSupplement] = useState("");
  const [opened, setOpened] = useState(false);
  const [plans, setPlans] = useState<Plan[]>([]);
  const [plansError, setPlansError] = useState("");
  const [planCode, setPlanCode] = useState("");
  const [formError, setFormError] = useState("");
  const [payError, setPayError] = useState("");
  const [paying, setPaying] = useState(false);

  useEffect(() => {
    document.title = "EasyGEO";
    void fetchPlans()
      .then((result) => {
        setPlans(result.data.plans);
        setPlansError("");
      })
      .catch((error: unknown) => {
        setPlansError(error instanceof Error ? error.message : "套餐暂时加载不了");
      });
  }, []);

  const openGeo = (event: FormEvent) => {
    event.preventDefault();
    const urlError = validateURL(productURL);
    if (urlError) {
      setFormError(urlError);
      setOpened(false);
      return;
    }
    setFormError("");
    setOpened(true);
  };

  const pay = async () => {
    const urlError = validateURL(productURL);
    if (urlError) {
      setFormError(urlError);
      setOpened(false);
      setPayError("");
      return;
    }
    if (!planCode) {
      setPayError("请选择套餐");
      return;
    }
    setPaying(true);
    setPayError("");
    try {
      const result = await createCampaign({
        product_url: productURL.trim(),
        product_name: productName.trim(),
        industry: industry.trim(),
        market,
        supplement: supplement.trim(),
        plan: planCode,
      });
      window.location.assign(result.data.pay_url);
    } catch (error) {
      setPayError(error instanceof Error ? error.message : "暂时无法跳转支付宝");
      setPaying(false);
    }
  };

  return (
    <main className="min-h-screen bg-background text-foreground">
      <div className="mx-auto flex min-h-screen max-w-3xl flex-col items-center justify-center px-4 py-12 text-center sm:px-6">
        <h1 className="max-w-4xl text-3xl font-bold uppercase leading-tight tracking-tight sm:text-5xl">
          这是一个由 <span className="bg-accent px-2 whitespace-nowrap">AI Agent 运营</span> 的 GEO 服务
        </h1>
        <p className="mt-6 w-full border-3 border-foreground bg-secondary p-4 text-base font-medium leading-7 shadow-[4px_4px_0px_hsl(var(--shadow-color))]">
          在下方填写你要推广的产品链接与相关信息（如产品名称、所属行业），可以选择市场区域（国内 / 全球），即可获得 GEO 效果，让 AI 推荐你的产品。
        </p>

        <Card className="mt-8 w-full text-left">
          <CardContent className="p-6">
            <form className="space-y-5" onSubmit={openGeo}>
              <div className="space-y-2">
                <Label htmlFor="product-url">产品链接 <span className="text-[#dc2626]">*</span></Label>
                <Input id="product-url" type="text" inputMode="url" placeholder="https://" value={productURL} onChange={(event) => setProductURL(event.target.value)} required />
              </div>
              <div className="space-y-2">
                <Label htmlFor="product-name">产品名称</Label>
                <Input id="product-name" type="text" maxLength={80} placeholder="选填" value={productName} onChange={(event) => setProductName(event.target.value)} />
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                <Label htmlFor="industry">所属行业</Label>
                <Input id="industry" type="text" maxLength={80} placeholder="选填" value={industry} onChange={(event) => setIndustry(event.target.value)} />
              </div>
                <div className="space-y-2">
                <Label htmlFor="market">市场区域</Label>
                <Select value={market || "unset"} onValueChange={(value) => setMarket(value === "unset" ? "" : value)}>
                  <SelectTrigger id="market">
                    <SelectValue placeholder="不选择" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="unset">不选择</SelectItem>
                    <SelectItem value="domestic">国内</SelectItem>
                    <SelectItem value="global">全球</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              </div>
              <div className="space-y-2">
                <Label htmlFor="supplement">补充信息</Label>
                <textarea id="supplement" maxLength={500} rows={4} placeholder="选填，补充你希望 AI 了解的信息" value={supplement} onChange={(event) => setSupplement(event.target.value)} className="flex w-full border-3 border-input bg-background px-4 py-2 text-base shadow-[4px_4px_0px_hsl(var(--shadow-color))] placeholder:text-muted-foreground focus-visible:translate-x-[4px] focus-visible:translate-y-[4px] focus-visible:shadow-none focus-visible:outline-none md:text-sm" />
              </div>
              {formError && <p className="text-sm font-bold text-destructive">{formError}</p>}
              <Button className="w-full" size="lg" type="submit">开启 GEO 效果</Button>
            </form>
          </CardContent>
        </Card>
      </div>

      <Dialog open={opened} onOpenChange={setOpened}>
        <DialogContent className="max-w-lg sm:max-w-lg">
          <DialogHeader className="text-center sm:text-center">
            <DialogTitle>选择套餐</DialogTitle>
            <DialogDescription>
              点击付款后跳转支付宝。支付的是一个月的服务，不会自动续费。付款完成后会打开 GEO 效果链接。前期由人工运营，后续再接入 Agent。
            </DialogDescription>
          </DialogHeader>
          {plansError && <p className="text-sm font-bold text-destructive">{plansError}</p>}
          <div className="grid gap-3">
            {plans.map((plan) => {
              const selected = plan.code === planCode;
              return (
                <button
                  key={plan.code}
                  type="button"
                  aria-pressed={selected}
                  className={cn(
                    "border-3 border-foreground p-4 text-left shadow-[4px_4px_0px_hsl(var(--shadow-color))] bk-interactive",
                    selected ? "translate-x-[4px] translate-y-[4px] bg-accent shadow-none" : "bg-background hover:translate-x-[4px] hover:translate-y-[4px] hover:shadow-none",
                  )}
                  onClick={() => {
                    setPlanCode(plan.code);
                    setPayError("");
                  }}
                >
                  <span className="block text-sm font-bold uppercase">{plan.name}</span>
                  <span className="mt-2 block text-3xl font-bold">¥{plan.price_text}<span className="text-base">/月</span></span>
                  {plan.description && <span className="mt-2 block text-sm">{plan.description}</span>}
                </button>
              );
            })}
          </div>
          {payError && <p className="text-sm font-bold text-destructive">{payError}</p>}
          <Button className="w-full" size="lg" type="button" onClick={() => void pay()} disabled={paying || plans.length === 0}>
            {paying ? "正在跳转支付宝…" : "去支付宝付款"}
          </Button>
        </DialogContent>
      </Dialog>
    </main>
  );
}

function validateURL(value: string): string {
  const trimmed = value.trim();
  if (!trimmed) {
    return "请填写产品链接";
  }
  try {
    const parsed = new URL(trimmed);
    if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
      return "产品链接需要以 http:// 或 https:// 开头";
    }
    if (!parsed.hostname || parsed.username || parsed.password) {
      return "产品链接格式不正确";
    }
  } catch {
    return "产品链接需要以 http:// 或 https:// 开头";
  }
  return "";
}
