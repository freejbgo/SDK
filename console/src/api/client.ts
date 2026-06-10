const API_BASE = '/api';

function getToken(): string | null {
  return localStorage.getItem('token');
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = getToken();
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...options.headers,
    },
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error ?? '请求失败');
  return data;
}

export const api = {
  login: (email: string, password: string) =>
    request<{ token: string; user: { id: string; email: string; company: string } }>('/auth/login', {
      method: 'POST', body: JSON.stringify({ email, password }),
    }),

  register: (email: string, password: string, company?: string) =>
    request<{ token: string; user: { id: string; email: string; company: string } }>('/auth/register', {
      method: 'POST', body: JSON.stringify({ email, password, company }),
    }),

  getApps: () =>
    request<{ id: string; name: string; platform: string; app_key: string; secret_key: string; status: string; created_at: string }[]>('/apps'),

  createApp: (name: string, platform: string, packageName?: string) =>
    request<{ id: string; appKey: string; secretKey: string }>('/apps', {
      method: 'POST', body: JSON.stringify({ name, platform, packageName }),
    }),

  deleteApp: (id: string) => request<{ message: string }>(`/apps/${id}`, { method: 'DELETE' }),

  getSdkVersions: () =>
    request<{ platform: string; version: string; changelog: string; download_url: string }[]>('/sdk/versions'),

  getEventStats: () =>
    request<{ total: number; byType: { type: string; count: number }[]; byLevel: { level: string; count: number }[] }>('/events/stats'),

  getEvents: (appKey?: string) =>
    request<{ id: string; app_key: string; type: string; level: string; detail: string; fingerprint: string; created_at: string }[]>(
      appKey ? `/events?appKey=${appKey}` : '/events',
    ),

  getCdnConfigs: () =>
    request<CdnConfig[]>('/cdn'),

  createCdnConfig: (data: CreateCdnPayload) =>
    request<{ id: string; message: string }>('/cdn', { method: 'POST', body: JSON.stringify(data) }),

  updateCdnConfig: (id: string, data: Partial<CreateCdnPayload>) =>
    request<{ message: string }>(`/cdn/${id}`, { method: 'PUT', body: JSON.stringify(data) }),

  deleteCdnConfig: (id: string) =>
    request<{ message: string }>(`/cdn/${id}`, { method: 'DELETE' }),

  getCdnProviders: () =>
    request<{ id: string; name: string; steps: string[] }[]>('/cdn/providers'),

  getEdgeNodes: () =>
    request<EdgeNode[]>('/edge'),

  createEdgeNode: (data: { name: string; host: string; region?: string; port?: number }) =>
    request<{ id: string; edgeToken: string; message: string }>('/edge', { method: 'POST', body: JSON.stringify(data) }),

  deleteEdgeNode: (id: string) =>
    request<{ message: string }>(`/edge/${id}`, { method: 'DELETE' }),
};

export interface CdnConfig {
  id: string;
  app_id: string;
  app_name: string;
  app_key: string;
  mode: 'third_party' | 'self_hosted';
  provider: string;
  cdn_domain: string;
  origin_domain: string;
  api_gateway: string;
  path_prefixes: string[];
  provider_config: Record<string, unknown>;
  status: string;
}

export interface CreateCdnPayload {
  appId: string;
  mode: 'third_party' | 'self_hosted';
  provider: string;
  cdnDomain: string;
  originDomain: string;
  apiGateway?: string;
  pathPrefixes?: string[];
  providerConfig?: Record<string, unknown>;
}

export interface EdgeNode {
  id: string;
  name: string;
  host: string;
  region: string;
  port: number;
  status: string;
  last_heartbeat: string | null;
  cache_hits: number;
  cache_misses: number;
}
