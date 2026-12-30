export type Envelope<T> = {
  success: boolean;
  message: string;
  data: T;
};

async function request<T>(path: string, init?: RequestInit): Promise<Envelope<T>> {
  const response = await fetch(path, { ...init, credentials: "same-origin" });
  const payload = (await response.json()) as Envelope<T>;
  if (!response.ok || !payload.success) {
    const error = new Error(payload.message || "请求失败") as Error & { status: number };
    error.status = response.status;
    throw error;
  }
  return payload;
}

export function fetchSession(): Promise<Envelope<{ username: string }>> {
  return request("/api/admin/session");
}

export function login(username: string, password: string): Promise<Envelope<{ username: string }>> {
  return request("/api/admin/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username, password }),
  });
}

export function logout(): Promise<Envelope<Record<string, never>>> {
  return request("/api/admin/logout", { method: "POST" });
}

export type Campaign = {
  id: number;
  public_code: string;
  product_url: string;
  product_name: string;
  industry: string;
  market_text: string;
  supplement: string;
  contact_text: string;
  plan_name: string;
  amount_text: string;
  status: string;
  status_text: string;
  ai_view_count: number;
  ai_citation_count: number;
  effect_note: string;
  effect_path: string;
  effect_url?: string;
  created_at: string;
  paid_at?: string;
};

export function fetchCampaigns(): Promise<Envelope<{ campaigns: Campaign[] }>> {
  return request("/api/admin/geo/campaigns");
}

export function updateEffect(input: {
  id: number;
  ai_view_count: number;
  ai_citation_count: number;
  effect_note: string;
}): Promise<Envelope<Record<string, never>>> {
  return request("/api/admin/geo/campaigns/effect", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
}
