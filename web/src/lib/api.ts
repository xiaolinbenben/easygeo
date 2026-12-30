export type Envelope<T> = {
  success: boolean;
  message: string;
  data: T;
};

export type Plan = {
  code: string;
  name: string;
  description: string;
  price_text: string;
  amount_cents: number;
};

export type Campaign = {
  public_code: string;
  product_url: string;
  product_name: string;
  industry: string;
  market: string;
  market_text: string;
  supplement: string;
  contact_type: string;
  contact_value: string;
  contact_text: string;
  plan: string;
  plan_name: string;
  status: string;
  status_text: string;
  ai_view_count: number;
  ai_citation_count: number;
  effect_note: string;
  effect_path: string;
  created_at: string;
  updated_at: string;
};

export type CreateCampaignInput = {
  product_url: string;
  product_name: string;
  industry: string;
  market: string;
  supplement: string;
  plan: string;
};

async function request<T>(path: string, init?: RequestInit): Promise<Envelope<T>> {
  const response = await fetch(path, init);
  const payload = (await response.json()) as Envelope<T>;
  if (!response.ok || !payload.success) {
    throw new Error(payload.message || "请求失败");
  }
  return payload;
}

export function fetchPlans(): Promise<Envelope<{ plans: Plan[] }>> {
  return request("/api/geo/plans");
}

export function createCampaign(input: CreateCampaignInput): Promise<Envelope<{ public_code: string; effect_path: string; pay_url: string }>> {
  return request("/api/geo/campaigns", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
}

export function fetchCampaign(code: string): Promise<Envelope<Campaign>> {
  return request(`/api/geo/campaigns/${code}`);
}

export function saveContact(code: string, contactType: string, contactValue: string): Promise<Envelope<Campaign>> {
  return request(`/api/geo/campaigns/${code}/contact`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ contact_type: contactType, contact_value: contactValue }),
  });
}
