import { readToken } from '../auth/session'
import { normalizeOptionalHttpUrl } from '../sdkSessionUrl'

const apiFetchTimeoutMs = 120_000

function apiFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const next: RequestInit = { ...init }
  if (!next.signal) {
    next.signal = AbortSignal.timeout(apiFetchTimeoutMs)
  }
  return fetch(input, next)
}

export type ApiErrorBody = {
  error?: { code?: string }
}

async function mailRelated503Error(resp: Response): Promise<Error> {
  try {
    const body = (await resp.json()) as ApiErrorBody
    if (body.error?.code === 'mail_send_failed') {
      return new Error('mail_send_failed')
    }
  } catch {
    // ignore parse errors
  }
  return new Error('mail_unavailable')
}

export type Branding = {
  productName: string
  browserTitle: string
  customerConsoleTitle?: string
  operatorConsoleTitle?: string
  logoUrl?: string
  faviconUrl?: string
  footer?: string
  showVersion?: boolean
  timezone?: string
  registrationEnabled?: boolean
  emailVerificationRequired?: boolean
}

function asString(value: unknown, fallback = ''): string {
  return typeof value === 'string' ? value : fallback
}

function asStringArray(value: unknown): string[] {
  if (!Array.isArray(value)) {
    return []
  }
  return value.filter((x): x is string => typeof x === 'string')
}

function asItemArray<T>(value: unknown): T[] {
  return Array.isArray(value) ? (value as T[]) : []
}

export async function apiErrorCode(resp: Response): Promise<string> {
  try {
    const body = (await resp.json()) as ApiErrorBody
    return body.error?.code ?? ''
  } catch {
    return ''
  }
}

function asBool(value: unknown): boolean {
  return value === true
}

function normalizeBranding(raw: Branding): Branding {
  const productName = asString(raw.productName, 'Shield')
  const browserTitle = asString(raw.browserTitle, productName)
  const logoUrl = asString(raw.logoUrl)
  const faviconUrl = asString(raw.faviconUrl)
  return {
    ...raw,
    productName,
    browserTitle,
    registrationEnabled: asBool(raw.registrationEnabled),
    emailVerificationRequired: asBool(raw.emailVerificationRequired),
    customerConsoleTitle: raw.customerConsoleTitle != null ? asString(raw.customerConsoleTitle) : undefined,
    operatorConsoleTitle: raw.operatorConsoleTitle != null ? asString(raw.operatorConsoleTitle) : undefined,
    footer: raw.footer != null ? asString(raw.footer) : undefined,
    timezone: raw.timezone != null ? asString(raw.timezone) : undefined,
    logoUrl: logoUrl === '' ? undefined : logoUrl,
    faviconUrl: faviconUrl === '' ? undefined : faviconUrl,
  }
}

export type AuthResult = {
  token: string
  role: string
}

export type Instance = {
  id: string
  name: string
  status: string
  displayStatus?: string
  expireAt: string
  deviceLimit: number
  concurrencyLimit: number
  bandwidthMbps: number
}

export type InstanceQuota = { count: number; limit: number }

export type InstanceList = {
  items: Instance[]
  nextCursor: string
  instanceQuota?: InstanceQuota
}

export type InstanceKey = {
  id: string
  prefix: string
  createdAt: string
  revokedAt: string | null
}

export type InstanceKeyCreate = {
  id: string
  key: string
  prefix: string
}

export type InstanceRule = {
  id: string
  name: string
  localPort: number
  nodePort: number
  originHost: string
  originPort: number
  createdAt: string
}

export type CreateInstanceRuleBody = {
  name: string
  localPort: number
  originHost: string
  originPort: number
}

export type UpdateInstanceRuleBody = {
  name: string
  originHost: string
  originPort: number
}

function authHeaders(): HeadersInit {
  const token = readToken()
  if (!token) {
    throw new Error('unauthorized')
  }
  return {
    Accept: 'application/json',
    Authorization: `Bearer ${token}`,
  }
}

export async function fetchBranding(): Promise<Branding> {
  const resp = await apiFetch('/v1/branding', { headers: { Accept: 'application/json' } })
  if (!resp.ok) {
    throw new Error('branding unavailable')
  }
  return normalizeBranding((await resp.json()) as Branding)
}

export async function login(loginName: string, password: string): Promise<AuthResult> {
  const resp = await apiFetch('/v1/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify({ loginName, password }),
  })
  if (resp.status === 403) {
    try {
      const err = (await resp.json()) as { error?: { code?: string } }
      if (err.error?.code === 'email_not_verified') {
        throw new Error('email_not_verified')
      }
    } catch (e) {
      if (e instanceof Error && e.message === 'email_not_verified') {
        throw e
      }
    }
  }
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (!resp.ok) {
    throw new Error('login failed')
  }
  return (await resp.json()) as AuthResult
}

export type RegisterResult = AuthResult | { pendingVerification: true }

export async function register(
  loginName: string,
  email: string,
  password: string,
): Promise<RegisterResult> {
  const resp = await apiFetch('/v1/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify({ loginName, email, password }),
  })
  if (resp.status === 503) {
    throw await mailRelated503Error(resp)
  }
  if (resp.status === 204) {
    return { pendingVerification: true }
  }
  if (!resp.ok) {
    throw new Error('register_failed')
  }
  return (await resp.json()) as AuthResult
}

export async function postVerifyEmail(token: string): Promise<void> {
  const resp = await apiFetch('/v1/auth/verify-email', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ token }),
  })
  if (resp.status === 400) {
    throw new Error('invalid_token')
  }
  if (resp.status !== 204) {
    throw new Error('verify_failed')
  }
}

const operatorBackupTimeoutMs = 900_000 // pg_dump via API can exceed default apiFetch (2m)

export async function postOperatorBackupRun(): Promise<void> {
  const resp = await apiFetch('/v1/operator/backup/run', {
    method: 'POST',
    headers: authHeaders(),
    signal: AbortSignal.timeout(operatorBackupTimeoutMs),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 400) {
    const body = (await resp.json()) as ApiErrorBody
    const code = body.error?.code?.trim()
    if (code) {
      throw new Error(code)
    }
    throw new Error('backup_failed')
  }
  if (resp.status !== 204) {
    throw new Error('backup_failed')
  }
}

export async function logout(token: string): Promise<void> {
  const resp = await apiFetch('/v1/auth/logout', {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}` },
  })
  if (resp.status !== 204 && !resp.ok) {
    throw new Error('logout failed')
  }
}

export async function changePassword(oldPassword: string, newPassword: string): Promise<void> {
  const resp = await apiFetch('/v1/auth/password', {
    method: 'POST',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ oldPassword, newPassword }),
  })
  if (resp.status === 204) {
    return
  }
  let code = ''
  try {
    const body = (await resp.json()) as ApiErrorBody
    code = body.error?.code ?? ''
  } catch {
    code = ''
  }
  if (resp.status === 401 && code === 'wrong_password') {
    throw new Error('wrong_password')
  }
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  throw new Error('change_password_failed')
}

export async function listInstances(cursor?: string): Promise<InstanceList> {
  const qs = cursor ? `?cursor=${encodeURIComponent(cursor)}` : ''
  const resp = await apiFetch(`/v1/instances${qs}`, { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (!resp.ok) {
    throw new Error('list_instances_failed')
  }
  const body = (await resp.json()) as {
    items?: unknown
    nextCursor?: unknown
    instanceQuota?: { count?: unknown; limit?: unknown }
  }
  let instanceQuota: InstanceQuota | undefined
  const q = body.instanceQuota
  if (q && typeof q.count === 'number' && typeof q.limit === 'number') {
    instanceQuota = { count: q.count, limit: q.limit }
  }
  return {
    items: asItemArray<Instance>(body.items),
    nextCursor: typeof body.nextCursor === 'string' ? body.nextCursor : '',
    instanceQuota,
  }
}

export async function getInstance(id: string): Promise<Instance> {
  const resp = await apiFetch(`/v1/instances/${encodeURIComponent(id)}`, { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (!resp.ok) {
    throw new Error('get_instance_failed')
  }
  return (await resp.json()) as Instance
}

export async function disableInstance(id: string): Promise<void> {
  const resp = await apiFetch(`/v1/instances/${encodeURIComponent(id)}/disable`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 409) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'disable_instance_failed')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'disable_instance_failed')
  }
}

export async function enableInstance(id: string): Promise<void> {
  const resp = await apiFetch(`/v1/instances/${encodeURIComponent(id)}/enable`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    try {
      const body = (await resp.json()) as ApiErrorBody
      if (body.error?.code === 'instance_cap_reached') {
        throw new Error('instance_cap_reached')
      }
    } catch (e) {
      if (e instanceof Error && e.message === 'instance_cap_reached') {
        throw e
      }
    }
  }
  if (resp.status === 409) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'enable_instance_failed')
  }
  if (resp.status !== 204 && !resp.ok) {
    throw new Error('enable_instance_failed')
  }
}

export async function deleteInstance(id: string): Promise<void> {
  const resp = await apiFetch(`/v1/instances/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'delete_instance_failed')
  }
}

export async function listInstanceKeys(instanceID: string): Promise<{ items: InstanceKey[] }> {
  const resp = await apiFetch(`/v1/instances/${encodeURIComponent(instanceID)}/keys`, {
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (!resp.ok) {
    throw new Error('list_keys_failed')
  }
  const body = (await resp.json()) as { items?: unknown }
  return { items: asItemArray<InstanceKey>(body.items) }
}

export async function createInstanceKey(instanceID: string): Promise<InstanceKeyCreate> {
  const resp = await apiFetch(`/v1/instances/${encodeURIComponent(instanceID)}/keys`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'create_key_failed')
  }
  return (await resp.json()) as InstanceKeyCreate
}

export async function revokeInstanceKey(instanceID: string, keyID: string): Promise<void> {
  const resp = await apiFetch(
    `/v1/instances/${encodeURIComponent(instanceID)}/keys/${encodeURIComponent(keyID)}/revoke`,
    {
      method: 'POST',
      headers: authHeaders(),
    },
  )
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'revoke_key_failed')
  }
}

export async function listInstanceRules(instanceID: string): Promise<{ items: InstanceRule[] }> {
  const resp = await apiFetch(`/v1/instances/${encodeURIComponent(instanceID)}/rules`, {
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (!resp.ok) {
    throw new Error('list_rules_failed')
  }
  const body = (await resp.json()) as { items?: unknown }
  return { items: asItemArray<InstanceRule>(body.items) }
}

export async function createInstanceRule(
  instanceID: string,
  body: CreateInstanceRuleBody,
): Promise<InstanceRule> {
  const resp = await apiFetch(`/v1/instances/${encodeURIComponent(instanceID)}/rules`, {
    method: 'POST',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(body),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'create_rule_failed')
  }
  return (await resp.json()) as InstanceRule
}

export async function updateInstanceRule(
  instanceID: string,
  ruleID: string,
  body: UpdateInstanceRuleBody,
): Promise<InstanceRule> {
  const resp = await apiFetch(
    `/v1/instances/${encodeURIComponent(instanceID)}/rules/${encodeURIComponent(ruleID)}`,
    {
      method: 'PUT',
      headers: {
        ...authHeaders(),
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(body),
    },
  )
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'update_rule_failed')
  }
  return (await resp.json()) as InstanceRule
}

export async function deleteInstanceRule(instanceID: string, ruleID: string): Promise<void> {
  const resp = await apiFetch(
    `/v1/instances/${encodeURIComponent(instanceID)}/rules/${encodeURIComponent(ruleID)}`,
    {
      method: 'DELETE',
      headers: authHeaders(),
    },
  )
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'delete_rule_failed')
  }
}

export async function createInstance(name: string): Promise<Instance> {
  const resp = await apiFetch('/v1/instances', {
    method: 'POST',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ name }),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    try {
      const err = (await resp.json()) as { error?: { code?: string } }
      if (err.error?.code === 'instance_cap_reached') {
        throw new Error('instance_cap_reached')
      }
    } catch (e) {
      if (e instanceof Error && e.message === 'instance_cap_reached') {
        throw e
      }
    }
    throw new Error('create_instance_forbidden')
  }
  if (resp.status === 409) {
    const code = await apiErrorCode(resp)
    if (code === 'name_taken') {
      throw new Error('name_taken')
    }
  }
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'create_instance_failed')
  }
  return (await resp.json()) as Instance
}

export type OperatorNode = {
  id: string
  name: string
  host: string
  dialAddrs: string[]
  egressIps: string[]
  dialAddrs6: string[]
  egressIps6: string[]
  region: string
  isp: string
  spkiSha256: string | null
  trusted: boolean
  gostOk: boolean
  lastHeartbeatAt: string | null
  listenPorts: number[]
  nodeGroupName: string
  nodeGroupId: string
}

function normalizeOperatorNode(raw: Record<string, unknown>): OperatorNode {
  const dialAddrs = asStringArray(raw.dialAddrs)
  const egressIps = asStringArray(raw.egressIps)
  const legacyDial = asString(raw.dialAddr)
  const legacyEgress = asString(raw.egressIp)
  return {
    id: asString(raw.id),
    name: asString(raw.name),
    host: asString(raw.host),
    dialAddrs: dialAddrs.length > 0 ? dialAddrs : legacyDial ? [legacyDial] : [],
    egressIps: egressIps.length > 0 ? egressIps : legacyEgress ? [legacyEgress] : [],
    dialAddrs6: asStringArray(raw.dialAddrs6),
    egressIps6: asStringArray(raw.egressIps6),
    region: asString(raw.region),
    isp: asString(raw.isp),
    spkiSha256: typeof raw.spkiSha256 === 'string' ? raw.spkiSha256 : null,
    trusted: raw.trusted === true,
    gostOk: raw.gostOk === true,
    lastHeartbeatAt: typeof raw.lastHeartbeatAt === 'string' ? raw.lastHeartbeatAt : null,
    listenPorts: Array.isArray(raw.listenPorts)
      ? raw.listenPorts.filter((n): n is number => typeof n === 'number' && Number.isFinite(n))
      : [],
    nodeGroupName: asString(raw.nodeGroupName),
    nodeGroupId: asString(raw.nodeGroupId),
  }
}

export type OperatorNodeGroup = {
  id: string
  name: string
  shared: boolean
}

export type CreateOperatorNodeBody = {
  name: string
  host?: string
  dialAddrs: string[]
  egressIps: string[]
  region: string
  isp?: string
  dialAddrs6?: string[]
  egressIps6?: string[]
  nodeGroupId?: string
}

import type { OperatorNodeAddressBody } from '../operatorNodeBody'

export type PatchOperatorNodeBody = OperatorNodeAddressBody

export type OperatorNodeCreateResult = {
  id: string
  secret: string
  serverCertPem: string
  serverKeyPem: string
}

export type NewInstanceDefaults = {
  trialDays: number | null
  deviceLimit: number | null
  concurrencyLimit: number | null
  bandwidthMbps: number | null
}

export type OperatorCustomer = {
  id: string
  loginName: string
  email: string
  status: 'active' | 'frozen'
  createdAt: string
  instanceCount: number
  instanceLimit: number
  maxInstances?: number | null
  newInstanceDefaults: NewInstanceDefaults
}

export async function listOperatorCustomers(
  cursor?: string,
): Promise<{ items: OperatorCustomer[]; nextCursor: string }> {
  const q = new URLSearchParams()
  if (cursor) {
    q.set('cursor', cursor)
  }
  const suffix = q.toString() ? `?${q.toString()}` : ''
  const resp = await apiFetch(`/v1/operator/customers${suffix}`, { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('list_customers_failed')
  }
  const body = (await resp.json()) as { items?: unknown; nextCursor?: unknown }
  return {
    items: asItemArray<OperatorCustomer>(body.items),
    nextCursor: typeof body.nextCursor === 'string' ? body.nextCursor : '',
  }
}

export async function createOperatorCustomer(
  loginName: string,
  email: string,
  password: string,
): Promise<OperatorCustomer> {
  const resp = await apiFetch('/v1/operator/customers', {
    method: 'POST',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ loginName, email, password }),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 409) {
    try {
      const err = (await resp.json()) as { error?: { code?: string } }
      throw new Error(err.error?.code ?? 'customer_conflict')
    } catch (e) {
      if (e instanceof Error && (e.message === 'email_taken' || e.message === 'login_name_taken')) {
        throw e
      }
      throw new Error('customer_conflict')
    }
  }
  if (resp.status !== 201) {
    throw new Error('create_customer_failed')
  }
  return (await resp.json()) as OperatorCustomer
}

export async function listAllOperatorCustomers(): Promise<OperatorCustomer[]> {
  const all: OperatorCustomer[] = []
  let cursor: string | undefined
  for (;;) {
    const data = await listOperatorCustomers(cursor)
    all.push(...data.items)
    if (!data.nextCursor) {
      break
    }
    cursor = data.nextCursor
  }
  return all
}

export async function patchOperatorCustomerNewInstanceDefaults(
  customerID: string,
  defaults: {
    trialDays: number
    deviceLimit: number
    bandwidthMbps: number
  },
): Promise<void> {
  const resp = await apiFetch(`/v1/operator/customers/${encodeURIComponent(customerID)}`, {
    method: 'PATCH',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      newInstanceDefaults: {
        ...defaults,
        concurrencyLimit: defaults.deviceLimit,
      },
    }),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'patch_customer_defaults_failed')
  }
}

export async function patchOperatorCustomerMaxInstances(
  customerID: string,
  maxInstances: number,
): Promise<void> {
  const resp = await apiFetch(`/v1/operator/customers/${encodeURIComponent(customerID)}`, {
    method: 'PATCH',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ maxInstances }),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'patch_customer_max_instances_failed')
  }
}

export async function clearOperatorCustomerMaxInstances(customerID: string): Promise<void> {
  const resp = await apiFetch(`/v1/operator/customers/${encodeURIComponent(customerID)}`, {
    method: 'PATCH',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ clearMaxInstances: true }),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'clear_customer_max_instances_failed')
  }
}

export async function clearOperatorCustomerNewInstanceDefaults(customerID: string): Promise<void> {
  const resp = await apiFetch(`/v1/operator/customers/${encodeURIComponent(customerID)}`, {
    method: 'PATCH',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ clearNewInstanceDefaults: true }),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'clear_customer_defaults_failed')
  }
}

export async function patchOperatorCustomerStatus(
  customerID: string,
  status: 'active' | 'frozen',
): Promise<void> {
  const resp = await apiFetch(`/v1/operator/customers/${encodeURIComponent(customerID)}`, {
    method: 'PATCH',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ status }),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'patch_customer_failed')
  }
}

export async function impersonateOperatorCustomer(
  customerID: string,
): Promise<{ token: string; role: string; email: string }> {
  const resp = await apiFetch(
    `/v1/operator/customers/${encodeURIComponent(customerID)}/impersonate`,
    { method: 'POST', headers: authHeaders() },
  )
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('impersonate_failed')
  }
  return (await resp.json()) as { token: string; role: string; email: string }
}

export async function resetOperatorCustomerPassword(
  customerID: string,
  newPassword: string,
): Promise<void> {
  const resp = await apiFetch(
    `/v1/operator/customers/${encodeURIComponent(customerID)}/password`,
    {
      method: 'POST',
      headers: {
        ...authHeaders(),
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ newPassword }),
    },
  )
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204) {
    throw new Error('reset_customer_password_failed')
  }
}

export async function deleteOperatorCustomer(customerID: string): Promise<void> {
  const resp = await apiFetch(`/v1/operator/customers/${encodeURIComponent(customerID)}`, {
    method: 'DELETE',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'delete_customer_failed')
  }
}

export async function listOperatorNodeGroups(): Promise<{ items: OperatorNodeGroup[] }> {
  const resp = await apiFetch('/v1/operator/node-groups', { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('list_node_groups_failed')
  }
  const body = (await resp.json()) as { items?: unknown }
  return { items: asItemArray<OperatorNodeGroup>(body.items) }
}

export async function createOperatorNodeGroup(name: string): Promise<OperatorNodeGroup> {
  const resp = await apiFetch('/v1/operator/node-groups', {
    method: 'POST',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ name }),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'create_node_group_failed')
  }
  return (await resp.json()) as OperatorNodeGroup
}

export async function listOperatorNodes(): Promise<{ items: OperatorNode[] }> {
  const resp = await apiFetch('/v1/operator/nodes', { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('list_nodes_failed')
  }
  const body = (await resp.json()) as { items?: unknown }
  const items = asItemArray<Record<string, unknown>>(body.items).map(normalizeOperatorNode)
  return { items }
}

export async function createOperatorNode(body: CreateOperatorNodeBody): Promise<OperatorNodeCreateResult> {
  const payload: Record<string, unknown> = {
    name: body.name,
    dialAddrs: body.dialAddrs,
    egressIps: body.egressIps,
    region: body.region,
    isp: body.isp ?? '',
  }
  if (body.host !== undefined && body.host.trim() !== '') {
    payload.host = body.host
  }
  if (body.dialAddrs6 !== undefined && body.egressIps6 !== undefined) {
    payload.dialAddrs6 = body.dialAddrs6
    payload.egressIps6 = body.egressIps6
  }
  if (body.nodeGroupId) {
    payload.nodeGroupId = body.nodeGroupId
  }
  const resp = await apiFetch('/v1/operator/nodes', {
    method: 'POST',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 409) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'node_conflict')
  }
  if (resp.status === 400) {
    throw new Error('invalid_body')
  }
  if (!resp.ok) {
    throw new Error('create_node_failed')
  }
  return (await resp.json()) as OperatorNodeCreateResult
}

export async function patchOperatorNode(nodeID: string, body: PatchOperatorNodeBody): Promise<void> {
  const resp = await apiFetch(`/v1/operator/nodes/${encodeURIComponent(nodeID)}`, {
    method: 'PATCH',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(body),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status === 409) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'node_conflict')
  }
  if (resp.status === 400) {
    throw new Error('invalid_body')
  }
  if (resp.status !== 204 && !resp.ok) {
    throw new Error('patch_node_failed')
  }
}

export async function deleteOperatorNode(nodeID: string): Promise<void> {
  const resp = await apiFetch(`/v1/operator/nodes/${encodeURIComponent(nodeID)}`, {
    method: 'DELETE',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'delete_node_failed')
  }
}

export async function untrustOperatorNode(nodeID: string): Promise<void> {
  const resp = await apiFetch(`/v1/operator/nodes/${encodeURIComponent(nodeID)}/untrust`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'untrust_node_failed')
  }
}

export async function trustOperatorNode(nodeID: string): Promise<void> {
  const resp = await apiFetch(`/v1/operator/nodes/${encodeURIComponent(nodeID)}/trust`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 409) {
    let code = ''
    try {
      const body = (await resp.json()) as ApiErrorBody
      code = body.error?.code ?? ''
    } catch {
      code = ''
    }
    if (code === 'spki_required') {
      throw new Error('spki_required')
    }
  }
  if (resp.status !== 204 && !resp.ok) {
    throw new Error('trust_node_failed')
  }
}

export type OperatorInstanceRule = {
  id: string
  name: string
  localPort: number
  nodePort: number
  originHost: string
  originPort: number
  createdAt: string
}

export type OperatorInstance = {
  id: string
  customerLoginName: string
  customerEmail: string
  name: string
  status: string
  displayStatus?: string
  expireAt: string
  deviceLimit: number
  concurrencyLimit: number
  bandwidthMbps: number
  nodeGroupId: string | null
  rules: OperatorInstanceRule[]
}

export type OperatorUsageSummary = {
  instanceCount: number
  activeSessions: number
  bandwidthMeasured: boolean
}

export type OperatorUsageRow = {
  instanceId: string
  customerLoginName: string
  customerEmail: string
  instanceName: string
  status: string
  activeSessions: number
  activeDevices: number
  deviceLimit: number
  concurrencyLimit: number
  bandwidthMbps: number
  bandwidthUsedMbps: number | null
}

export type OperatorAuditEvent = {
  id: string
  actorUserId: string
  action: string
  targetType: string
  targetId: string
  detail: unknown
  createdAt: string
}

export type OperatorAlert = {
  kind: string
  severity: string
  summary: string
  nodeId?: string
  nodeName?: string
  instanceId?: string
  instanceName?: string
  customerLoginName?: string
  customerEmail?: string
  occurredAt: string
}

export async function fetchOperatorAlerts(): Promise<{
  items: OperatorAlert[]
  webhookConfigured: boolean
  thresholds: { nodeOfflineAfter: string; instanceExpireWarn: string }
}> {
  const resp = await apiFetch('/v1/operator/alerts', { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('operator_alerts_failed')
  }
  const body = (await resp.json()) as {
    items?: unknown
    webhookConfigured?: unknown
    thresholds?: { nodeOfflineAfter?: string; instanceExpireWarn?: string }
  }
  return {
    items: asItemArray<OperatorAlert>(body.items),
    webhookConfigured: body.webhookConfigured === true,
    thresholds: {
      nodeOfflineAfter: asString(body.thresholds?.nodeOfflineAfter, '5m'),
      instanceExpireWarn: asString(body.thresholds?.instanceExpireWarn, '7d'),
    },
  }
}

export async function postOperatorAlertsWebhookTest(): Promise<void> {
  const resp = await apiFetch('/v1/operator/alerts/webhook-test', {
    method: 'POST',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 409) {
    throw new Error('webhook_not_configured')
  }
  if (resp.status !== 204) {
    throw new Error('webhook_test_failed')
  }
}

export async function fetchOperatorAudit(limit = 100): Promise<{ items: OperatorAuditEvent[] }> {
  const resp = await apiFetch(`/v1/operator/audit?limit=${encodeURIComponent(String(limit))}`, {
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('operator_audit_failed')
  }
  const body = (await resp.json()) as { items?: unknown }
  return { items: asItemArray<OperatorAuditEvent>(body.items) }
}

export async function fetchOperatorUsage(): Promise<{
  summary: OperatorUsageSummary
  items: OperatorUsageRow[]
}> {
  const resp = await apiFetch('/v1/operator/usage', { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('operator_usage_failed')
  }
  const body = (await resp.json()) as { summary?: OperatorUsageSummary; items?: unknown }
  const summary = body.summary ?? {
    instanceCount: 0,
    activeSessions: 0,
    bandwidthMeasured: false,
  }
  return {
    summary,
    items: asItemArray<OperatorUsageRow>(body.items),
  }
}

export async function downloadOperatorUsageCsv(): Promise<void> {
  const resp = await apiFetch('/v1/operator/usage/export.csv', { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('operator_usage_export_failed')
  }
  const blob = await resp.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'shield-usage.csv'
  a.click()
  URL.revokeObjectURL(url)
}

export async function createOperatorCustomerInstance(
  customerID: string,
  name: string,
): Promise<Instance> {
  const resp = await apiFetch(
    `/v1/operator/customers/${encodeURIComponent(customerID)}/instances`,
    {
      method: 'POST',
      headers: {
        ...authHeaders(),
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ name }),
    },
  )
  if (resp.status === 403) {
    try {
      const err = (await resp.json()) as { error?: { code?: string } }
      if (err.error?.code === 'instance_cap_reached') {
        throw new Error('instance_cap_reached')
      }
    } catch (e) {
      if (e instanceof Error && e.message === 'instance_cap_reached') {
        throw e
      }
    }
    throw new Error('forbidden')
  }
  if (resp.status === 409) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'name_taken')
  }
  if (!resp.ok) {
    throw new Error('create_operator_instance_failed')
  }
  return (await resp.json()) as Instance
}

export async function deleteOperatorInstance(id: string): Promise<void> {
  const resp = await apiFetch(`/v1/operator/instances/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    headers: authHeaders(),
  })
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'delete_operator_instance_failed')
  }
}

export type OperatorInstanceDetail = Instance & {
  customerLoginName: string
  customerEmail: string
  nodeGroupId?: string | null
}

export async function getOperatorInstance(id: string): Promise<OperatorInstanceDetail> {
  const resp = await apiFetch(`/v1/operator/instances/${encodeURIComponent(id)}`, {
    headers: authHeaders(),
  })
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('not_found')
  }
  if (!resp.ok) {
    throw new Error('get_operator_instance_failed')
  }
  return (await resp.json()) as OperatorInstanceDetail
}

function operatorInstancePath(id: string, suffix: string): string {
  return `/v1/operator/instances/${encodeURIComponent(id)}${suffix}`
}

export async function listOperatorInstanceKeys(
  instanceID: string,
): Promise<{ items: InstanceKey[] }> {
  const resp = await apiFetch(operatorInstancePath(instanceID, '/keys'), {
    headers: authHeaders(),
  })
  if (!resp.ok) {
    throw new Error('list_operator_keys_failed')
  }
  const body = (await resp.json()) as { items?: unknown }
  return { items: asItemArray<InstanceKey>(body.items) }
}

export async function createOperatorInstanceKey(
  instanceID: string,
): Promise<InstanceKeyCreate> {
  const resp = await apiFetch(operatorInstancePath(instanceID, '/keys'), {
    method: 'POST',
    headers: authHeaders(),
  })
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'create_operator_key_failed')
  }
  return (await resp.json()) as InstanceKeyCreate
}

export async function revokeOperatorInstanceKey(
  instanceID: string,
  keyID: string,
): Promise<void> {
  const resp = await apiFetch(
    operatorInstancePath(instanceID, `/keys/${encodeURIComponent(keyID)}/revoke`),
    { method: 'POST', headers: authHeaders() },
  )
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'revoke_operator_key_failed')
  }
}

export async function listOperatorInstanceRules(
  instanceID: string,
): Promise<{ items: InstanceRule[] }> {
  const resp = await apiFetch(operatorInstancePath(instanceID, '/rules'), {
    headers: authHeaders(),
  })
  if (!resp.ok) {
    throw new Error('list_operator_rules_failed')
  }
  const body = (await resp.json()) as { items?: unknown }
  return { items: asItemArray<InstanceRule>(body.items) }
}

export async function createOperatorInstanceRule(
  instanceID: string,
  body: CreateInstanceRuleBody,
): Promise<InstanceRule> {
  const resp = await apiFetch(operatorInstancePath(instanceID, '/rules'), {
    method: 'POST',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(body),
  })
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'create_operator_rule_failed')
  }
  return (await resp.json()) as InstanceRule
}

export async function updateOperatorInstanceRule(
  instanceID: string,
  ruleID: string,
  body: UpdateInstanceRuleBody,
): Promise<InstanceRule> {
  const resp = await apiFetch(
    operatorInstancePath(instanceID, `/rules/${encodeURIComponent(ruleID)}`),
    {
      method: 'PUT',
      headers: {
        ...authHeaders(),
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(body),
    },
  )
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'update_operator_rule_failed')
  }
  return (await resp.json()) as InstanceRule
}

export async function deleteOperatorInstanceRule(
  instanceID: string,
  ruleID: string,
): Promise<void> {
  const resp = await apiFetch(
    operatorInstancePath(instanceID, `/rules/${encodeURIComponent(ruleID)}`),
    { method: 'DELETE', headers: authHeaders() },
  )
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'delete_operator_rule_failed')
  }
}

export async function listOperatorInstances(): Promise<{ items: OperatorInstance[] }> {
  const resp = await apiFetch('/v1/operator/instances', { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('list_operator_instances_failed')
  }
  const raw = (await resp.json()) as { items?: OperatorInstance[] | null }
  const items = Array.isArray(raw.items) ? raw.items.map(normalizeOperatorInstance) : []
  return { items }
}

export type PatchOperatorInstanceBody = {
  expireAt?: string
  deviceLimit?: number
  concurrencyLimit?: number
  bandwidthMbps?: number
  nodeGroupId?: string
  clearNodeGroup?: boolean
}

export async function patchOperatorInstance(
  id: string,
  body: PatchOperatorInstanceBody,
): Promise<OperatorInstance> {
  const resp = await apiFetch(`/v1/operator/instances/${id}`, {
    method: 'PATCH',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(body),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    try {
      const body = (await resp.json()) as ApiErrorBody
      if (body.error?.code === 'instance_cap_reached') {
        throw new Error('instance_cap_reached')
      }
    } catch (e) {
      if (e instanceof Error && e.message === 'instance_cap_reached') {
        throw e
      }
    }
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'patch_operator_instance_failed')
  }
  const out = (await resp.json()) as {
    id: string
    name: string
    status: string
    displayStatus?: string
    expireAt: string
    deviceLimit: number
    concurrencyLimit: number
    bandwidthMbps: number
    nodeGroupId?: string | null
  }
  return {
    id: out.id,
    customerLoginName: '',
    customerEmail: '',
    name: out.name,
    status: out.status,
    displayStatus: out.displayStatus,
    expireAt: out.expireAt,
    deviceLimit: out.deviceLimit,
    concurrencyLimit: out.concurrencyLimit,
    bandwidthMbps: out.bandwidthMbps,
    nodeGroupId: out.nodeGroupId ?? null,
    rules: [],
  }
}

export async function disableOperatorInstance(id: string): Promise<void> {
  const resp = await apiFetch(`/v1/operator/instances/${id}/disable`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 409) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'disable_operator_instance_failed')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'disable_operator_instance_failed')
  }
}

export async function enableOperatorInstance(id: string): Promise<void> {
  const resp = await apiFetch(`/v1/operator/instances/${id}/enable`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    try {
      const body = (await resp.json()) as ApiErrorBody
      if (body.error?.code === 'instance_cap_reached') {
        throw new Error('instance_cap_reached')
      }
    } catch (e) {
      if (e instanceof Error && e.message === 'instance_cap_reached') {
        throw e
      }
    }
    throw new Error('forbidden')
  }
  if (resp.status === 409) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'enable_operator_instance_failed')
  }
  if (resp.status !== 204 && !resp.ok) {
    throw new Error('enable_operator_instance_failed')
  }
}

export type OperatorSettings = {
  productName: string
  browserTitle: string
  customerConsoleTitle: string
  operatorConsoleTitle: string
  footer: string
  showVersion: boolean
  timezone: string
  pageSize: number
  registrationEnabled: boolean
  emailVerificationRequired: boolean
  trialDays: number
  trialDeviceLimit: number
  trialMaxInstances: number
  trialConcurrency?: number
  trialBandwidthMbps: number
  alertWebhookUrl: string
  mailEnabled: boolean
  smtpHost: string
  smtpPort: number
  smtpUser: string
  smtpPasswordConfigured?: boolean
  smtpFrom: string
  consolePublicUrl: string
  operatorNotifyEmail: string
  backupEnabled: boolean
  backupDirectory: string
  backupTimeLocal: string
  backupRetentionDays: number
  backupLastSuccessAt?: string
}

function normalizeOperatorInstance(raw: OperatorInstance): OperatorInstance {
  const rules = Array.isArray(raw.rules) ? raw.rules : []
  return {
    ...raw,
    customerLoginName: asString(raw.customerLoginName),
    customerEmail: asString(raw.customerEmail),
    name: asString(raw.name),
    status: asString(raw.status),
    expireAt: asString(raw.expireAt),
    nodeGroupId: raw.nodeGroupId ?? null,
    rules,
  }
}

function normalizeOperatorSettings(raw: OperatorSettings): OperatorSettings {
  const trialDeviceLimit = typeof raw.trialDeviceLimit === 'number' ? raw.trialDeviceLimit : 10
  const trialMaxInstances =
    typeof raw.trialMaxInstances === 'number' ? raw.trialMaxInstances : 10
  return {
    ...raw,
    productName: asString(raw.productName),
    browserTitle: asString(raw.browserTitle),
    customerConsoleTitle: asString(raw.customerConsoleTitle),
    operatorConsoleTitle: asString(raw.operatorConsoleTitle),
    footer: asString(raw.footer),
    timezone: asString(raw.timezone),
    alertWebhookUrl: asString(raw.alertWebhookUrl),
    smtpHost: asString(raw.smtpHost),
    smtpPort: typeof raw.smtpPort === 'number' ? raw.smtpPort : 587,
    smtpUser: asString(raw.smtpUser),
    smtpPasswordConfigured: raw.smtpPasswordConfigured === true,
    smtpFrom: asString(raw.smtpFrom),
    consolePublicUrl: asString(raw.consolePublicUrl),
    operatorNotifyEmail: asString(raw.operatorNotifyEmail),
    backupDirectory: asString(raw.backupDirectory),
    backupTimeLocal: asString(raw.backupTimeLocal),
    backupLastSuccessAt: raw.backupLastSuccessAt != null ? asString(raw.backupLastSuccessAt) : undefined,
    trialDeviceLimit,
    trialMaxInstances,
  }
}

export async function postForgotPassword(email: string): Promise<void> {
  const resp = await apiFetch('/v1/auth/forgot-password', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email }),
  })
  if (resp.status === 503) {
    throw await mailRelated503Error(resp)
  }
  if (resp.status !== 204) {
    throw new Error('forgot_password_failed')
  }
}

export async function postResetPasswordWithToken(token: string, newPassword: string): Promise<void> {
  const resp = await apiFetch('/v1/auth/reset-password', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ token, newPassword }),
  })
  if (resp.status === 400) {
    throw new Error('invalid_token')
  }
  if (resp.status !== 204) {
    throw new Error('reset_password_failed')
  }
}

export async function getOperatorSettings(): Promise<OperatorSettings> {
  const resp = await apiFetch('/v1/operator/settings', { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    throw new Error('get_settings_failed')
  }
  return normalizeOperatorSettings((await resp.json()) as OperatorSettings)
}

export type OperatorSettingsWritable = Omit<OperatorSettings, 'backupLastSuccessAt'>

export const operatorSettingsWritableKeys: (keyof OperatorSettingsWritable)[] = [
  'productName',
  'browserTitle',
  'customerConsoleTitle',
  'operatorConsoleTitle',
  'footer',
  'showVersion',
  'timezone',
  'pageSize',
  'registrationEnabled',
  'emailVerificationRequired',
  'trialDays',
  'trialDeviceLimit',
  'trialMaxInstances',
  'trialBandwidthMbps',
  'alertWebhookUrl',
  'mailEnabled',
  'smtpHost',
  'smtpPort',
  'smtpUser',
  'smtpFrom',
  'consolePublicUrl',
  'operatorNotifyEmail',
  'backupEnabled',
  'backupDirectory',
  'backupTimeLocal',
  'backupRetentionDays',
]

/** Payload for PUT /v1/operator/settings (read-only fields stripped, values normalized). */
export function operatorSettingsUpdatePayload(body: OperatorSettings): OperatorSettingsWritable {
  const { backupLastSuccessAt: _readOnly, ...rest } = body
  void _readOnly
  let backupTimeLocal = rest.backupTimeLocal.trim()
  const timeHead = /^(\d{2}:\d{2})/.exec(backupTimeLocal)
  if (timeHead) {
    backupTimeLocal = timeHead[1]
  }
  return {
    ...rest,
    productName: rest.productName.trim(),
    browserTitle: rest.browserTitle.trim(),
    customerConsoleTitle: rest.customerConsoleTitle.trim(),
    operatorConsoleTitle: rest.operatorConsoleTitle.trim(),
    footer: rest.footer.trim(),
    timezone: rest.timezone.trim(),
    alertWebhookUrl: normalizeOptionalHttpUrl(rest.alertWebhookUrl),
    smtpHost: rest.smtpHost.trim(),
    smtpPort: Math.round(rest.smtpPort),
    smtpUser: rest.smtpUser.trim(),
    smtpFrom: rest.smtpFrom.trim(),
    consolePublicUrl: normalizeOptionalHttpUrl(rest.consolePublicUrl),
    operatorNotifyEmail: rest.operatorNotifyEmail.trim(),
    backupDirectory: rest.backupDirectory.trim(),
    backupTimeLocal,
    pageSize: Math.round(rest.pageSize),
    trialDays: Math.round(rest.trialDays),
    trialDeviceLimit: Math.round(rest.trialDeviceLimit),
    trialMaxInstances: Math.round(rest.trialMaxInstances),
    trialBandwidthMbps: Math.round(rest.trialBandwidthMbps),
    backupRetentionDays: Math.round(rest.backupRetentionDays),
  }
}

/** Fields that differ from baseline after normalization (for PATCH /v1/operator/settings). */
export function operatorSettingsPatchPayload(
  current: OperatorSettings,
  baseline: OperatorSettings,
): Partial<OperatorSettingsWritable> {
  const cur = operatorSettingsUpdatePayload(current)
  const base = operatorSettingsUpdatePayload(baseline)
  const patch: Record<string, OperatorSettingsWritable[keyof OperatorSettingsWritable]> = {}
  for (const key of operatorSettingsWritableKeys) {
    if (cur[key] !== base[key]) {
      patch[key] = cur[key]
    }
  }
  return patch as Partial<OperatorSettingsWritable>
}

export type OperatorSettingsPatch = Partial<OperatorSettingsWritable> & { smtpPassword?: string }

export async function patchOperatorSettings(patch: OperatorSettingsPatch): Promise<void> {
  if (Object.keys(patch).length === 0) {
    return
  }
  const resp = await apiFetch('/v1/operator/settings', {
    method: 'PATCH',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(patch),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'update_settings_failed')
  }
}

/** Save only settings the user changed since the last load (independent fields). Returns true if any field was patched. */
export async function saveOperatorSettings(
  current: OperatorSettings,
  baseline: OperatorSettings,
  options?: { smtpPassword?: string },
): Promise<boolean> {
  const patch: OperatorSettingsPatch = operatorSettingsPatchPayload(current, baseline)
  const pw = options?.smtpPassword?.trim() ?? ''
  if (pw) {
    patch.smtpPassword = pw
  }
  if (Object.keys(patch).length === 0) {
    return false
  }
  await patchOperatorSettings(patch)
  return true
}

/** @deprecated Prefer saveOperatorSettings with baseline for partial PATCH. */
export async function updateOperatorSettings(body: OperatorSettings): Promise<void> {
  const resp = await apiFetch('/v1/operator/settings', {
    method: 'PUT',
    headers: {
      ...authHeaders(),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(operatorSettingsUpdatePayload(body)),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'update_settings_failed')
  }
}

export async function uploadOperatorLogo(file: File): Promise<void> {
  const form = new FormData()
  form.append('file', file)
  const resp = await apiFetch('/v1/operator/settings/logo', {
    method: 'PUT',
    headers: {
      Authorization: `Bearer ${readToken()}`,
    },
    body: form,
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status !== 204 && !resp.ok) {
    throw new Error('upload_logo_failed')
  }
}

export type SdkPackageInfo = {
  version: string
  filename: string
  sha256: string
  sizeBytes: number
  sessionUrl?: string
  apiHost?: string
}

export type SdkRepackResult = {
  sessionUrl: string
  apiHost: string
  message: string
}

const sdkRepackTimeoutMs = 1_800_000 // PC relink via Docker often exceeds default apiFetch (2m)

export async function postOperatorSdkRepack(): Promise<SdkRepackResult> {
  const resp = await apiFetch('/v1/operator/sdk/repack', {
    method: 'POST',
    headers: authHeaders(),
    signal: AbortSignal.timeout(sdkRepackTimeoutMs),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 400) {
    throw new Error('sdk_repack_bad_request')
  }
  if (!resp.ok) {
    let detail = ''
    try {
      const body = (await resp.json()) as { error?: { message?: string } }
      detail = body.error?.message?.trim() ?? ''
    } catch {
      detail = ''
    }
    throw new Error(detail || 'sdk_repack_failed')
  }
  return (await resp.json()) as SdkRepackResult
}

export async function fetchSdkPackageInfo(): Promise<SdkPackageInfo> {
  const resp = await apiFetch('/v1/sdk/package/info', { headers: authHeaders() })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('sdk_not_found')
  }
  if (!resp.ok) {
    throw new Error('sdk_info_failed')
  }
  return (await resp.json()) as SdkPackageInfo
}

/** One-time GET path; avoids loading large zips into memory and keeps the browser download gesture. */
export async function createSdkDownloadTicket(): Promise<{ path: string }> {
  const resp = await apiFetch('/v1/sdk/package/download-ticket', {
    method: 'POST',
    headers: authHeaders(),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (!resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'sdk_download_ticket_failed')
  }
  const body = (await resp.json()) as { path?: string }
  if (!body.path) {
    throw new Error('sdk_download_ticket_failed')
  }
  return { path: body.path }
}

export async function downloadSdkPackage(): Promise<Blob> {
  const resp = await apiFetch('/v1/sdk/package', {
    headers: authHeaders(),
    signal: AbortSignal.timeout(600_000),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status === 404) {
    throw new Error('sdk_not_found')
  }
  if (!resp.ok) {
    throw new Error('sdk_download_failed')
  }
  return resp.blob()
}

export async function uploadOperatorFavicon(file: File): Promise<void> {
  const form = new FormData()
  form.append('file', file)
  const resp = await apiFetch('/v1/operator/settings/favicon', {
    method: 'PUT',
    headers: {
      Authorization: `Bearer ${readToken()}`,
    },
    body: form,
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (resp.status === 403) {
    throw new Error('forbidden')
  }
  if (resp.status !== 204 && !resp.ok) {
    throw new Error('upload_favicon_failed')
  }
}

export type IPAccessScope = {
  mode: 'open' | 'blacklist' | 'whitelist'
  entries: string[]
  geoRegions?: string[]
}

export type GeoCountry = {
  code: string
  regionCode: string
}

export type GeoContinent = {
  code: string
  regionCode: string
  countries: GeoCountry[]
}

export type OperatorIPAccessGeoCatalog = {
  continents: GeoContinent[]
}

export type OperatorIPAccess = {
  control: IPAccessScope
  session: IPAccessScope
  nodeIngress: IPAccessScope
}

export async function getOperatorIPAccess(): Promise<OperatorIPAccess> {
  const resp = await apiFetch('/v1/operator/security/ip-access', { headers: authHeaders() })
  if (resp.status === 401) throw new Error('unauthorized')
  if (resp.status === 403) throw new Error('forbidden')
  if (!resp.ok) throw new Error('ip_access_get_failed')
  const body = (await resp.json()) as OperatorIPAccess
  return {
    control: normalizeIPScope(body.control),
    session: normalizeIPScope(body.session),
    nodeIngress: normalizeIPScope(body.nodeIngress),
  }
}

function normalizeIPScope(raw: IPAccessScope | undefined): IPAccessScope {
  const mode = raw?.mode === 'blacklist' || raw?.mode === 'whitelist' ? raw.mode : 'open'
  const entries = Array.isArray(raw?.entries) ? raw.entries.map(String) : []
  const geoRegions = Array.isArray(raw?.geoRegions) ? raw.geoRegions.map(String) : []
  return { mode, entries, geoRegions }
}

export async function getIPAccessGeoCatalog(
  audience: InstanceIPAccessAudience = 'operator',
): Promise<OperatorIPAccessGeoCatalog> {
  const path =
    audience === 'operator'
      ? '/v1/operator/security/ip-access/geo-catalog'
      : '/v1/ip-access/geo-catalog'
  const resp = await apiFetch(path, { headers: authHeaders() })
  if (resp.status === 401) throw new Error('unauthorized')
  if (resp.status === 403) throw new Error('forbidden')
  if (!resp.ok) throw new Error('ip_access_geo_catalog_failed')
  const body = (await resp.json()) as OperatorIPAccessGeoCatalog
  return { continents: Array.isArray(body?.continents) ? body.continents : [] }
}

export async function getOperatorIPAccessGeoCatalog(): Promise<OperatorIPAccessGeoCatalog> {
  return getIPAccessGeoCatalog('operator')
}

export async function saveOperatorIPAccess(body: OperatorIPAccess): Promise<void> {
  const resp = await apiFetch('/v1/operator/security/ip-access', {
    method: 'PUT',
    headers: { ...authHeaders(), 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (resp.status === 401) throw new Error('unauthorized')
  if (resp.status === 403) throw new Error('forbidden')
  if (resp.status === 400) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'invalid_body')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'ip_access_put_failed')
  }
}

export type InstanceSessionIPAccess = {
  mode: 'inherit' | 'open' | 'blacklist' | 'whitelist'
  entries: string[]
  geoRegions: string[]
  inheritsPlatform?: boolean
  platformMode?: string
  platformEntries?: string[]
  platformGeoRegions?: string[]
}

function normalizeInstanceSessionIPScope(raw: Partial<InstanceSessionIPAccess> | undefined): InstanceSessionIPAccess {
  const modeRaw = raw?.mode
  const mode =
    modeRaw === 'inherit' || modeRaw === 'blacklist' || modeRaw === 'whitelist' || modeRaw === 'open'
      ? modeRaw
      : 'inherit'
  const entries = Array.isArray(raw?.entries) ? raw.entries.map(String) : []
  const geoRegions = Array.isArray(raw?.geoRegions) ? raw.geoRegions.map(String) : []
  return {
    mode,
    entries,
    geoRegions,
    inheritsPlatform: raw?.inheritsPlatform === true,
    platformMode: raw?.platformMode ? String(raw.platformMode) : undefined,
    platformEntries: Array.isArray(raw?.platformEntries) ? raw.platformEntries.map(String) : undefined,
    platformGeoRegions: Array.isArray(raw?.platformGeoRegions)
      ? raw.platformGeoRegions.map(String)
      : undefined,
  }
}

export type InstanceIPAccessScopeKind = 'session' | 'nodeIngress'
export type InstanceIPAccessAudience = 'operator' | 'customer'

function instanceIPAccessURL(
  instanceId: string,
  scope: InstanceIPAccessScopeKind,
  audience: InstanceIPAccessAudience,
): string {
  const seg = scope === 'session' ? 'session' : 'node-ingress'
  if (audience === 'operator') {
    return `/v1/operator/instances/${encodeURIComponent(instanceId)}/ip-access/${seg}`
  }
  return `/v1/instances/${encodeURIComponent(instanceId)}/ip-access/${seg}`
}

export async function getInstanceScopedIPAccess(
  instanceId: string,
  scope: InstanceIPAccessScopeKind,
  audience: InstanceIPAccessAudience,
): Promise<InstanceSessionIPAccess> {
  const resp = await apiFetch(instanceIPAccessURL(instanceId, scope, audience), { headers: authHeaders() })
  if (resp.status === 401) throw new Error('unauthorized')
  if (resp.status === 403) throw new Error('forbidden')
  if (resp.status === 404) throw new Error('not_found')
  if (!resp.ok) throw new Error('instance_ip_access_get_failed')
  const body = (await resp.json()) as InstanceSessionIPAccess
  return normalizeInstanceSessionIPScope(body)
}

export async function saveInstanceScopedIPAccess(
  instanceId: string,
  scope: InstanceIPAccessScopeKind,
  audience: InstanceIPAccessAudience,
  body: InstanceSessionIPAccess,
): Promise<void> {
  const resp = await apiFetch(instanceIPAccessURL(instanceId, scope, audience), {
    method: 'PUT',
    headers: { ...authHeaders(), 'Content-Type': 'application/json' },
    body: JSON.stringify({
      mode: body.mode,
      entries: body.entries,
      geoRegions: body.geoRegions,
    }),
  })
  if (resp.status === 401) throw new Error('unauthorized')
  if (resp.status === 403) throw new Error('forbidden')
  if (resp.status === 404) throw new Error('not_found')
  if (resp.status === 400) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'invalid_body')
  }
  if (resp.status !== 204 && !resp.ok) {
    const code = await apiErrorCode(resp)
    throw new Error(code || 'instance_ip_access_put_failed')
  }
}

export async function getOperatorInstanceSessionIPAccess(instanceId: string): Promise<InstanceSessionIPAccess> {
  return getInstanceScopedIPAccess(instanceId, 'session', 'operator')
}

export async function saveOperatorInstanceSessionIPAccess(
  instanceId: string,
  body: InstanceSessionIPAccess,
): Promise<void> {
  return saveInstanceScopedIPAccess(instanceId, 'session', 'operator', body)
}
