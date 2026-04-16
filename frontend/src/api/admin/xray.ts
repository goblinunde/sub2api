import { apiClient } from '../client'

export interface XraySubscription {
  id: number
  name: string
  url: string
  enabled: boolean
  user_agent: string
  refresh_interval_minutes: number
  last_sync_at: number | null
  last_sync_status: string
  last_error: string
  created_at: number
  updated_at: number
}

export interface XrayNode {
  id: number
  subscription_id: number
  name: string
  protocol: string
  server: string
  server_port: number
  raw_link: string
  node_hash: string
  enabled: boolean
  tls_enabled: boolean
  network: string
  security_mode: string
  metadata: Record<string, unknown>
  created_at: number
  updated_at: number
}

export interface XrayInstance {
  id: number
  name: string
  node_id: number
  enabled: boolean
  is_default: boolean
  listen_host: string
  listen_port: number
  inbound_type: string
  status: string
  pid: number | null
  config_path: string
  log_path: string
  last_started_at: number | null
  last_stopped_at: number | null
  last_error: string
  auto_start: boolean
  created_at: number
  updated_at: number
}

export interface CreateXraySubscriptionRequest {
  name: string
  url: string
  enabled?: boolean
  user_agent?: string
  refresh_interval_minutes?: number
}

export interface UpdateXraySubscriptionRequest {
  name?: string
  url?: string
  enabled?: boolean
  user_agent?: string
  refresh_interval_minutes?: number
}

export interface XraySubscriptionSyncResult {
  subscription: XraySubscription
  nodes: XrayNode[]
}

export interface CreateXrayInstanceRequest {
  name: string
  node_id: number
  enabled?: boolean
  is_default?: boolean
  listen_host?: string
  listen_port?: number
  inbound_type?: string
  auto_start?: boolean
}

export interface UpdateXrayInstanceRequest {
  name?: string
  node_id?: number
  enabled?: boolean
  listen_host?: string
  listen_port?: number
  inbound_type?: string
  auto_start?: boolean
}

export async function listSubscriptions(): Promise<XraySubscription[]> {
  const { data } = await apiClient.get<XraySubscription[]>('/admin/xray/subscriptions')
  return data
}

export async function getSubscription(id: number): Promise<XraySubscription> {
  const { data } = await apiClient.get<XraySubscription>(`/admin/xray/subscriptions/${id}`)
  return data
}

export async function createSubscription(
  request: CreateXraySubscriptionRequest
): Promise<XraySubscription> {
  const { data } = await apiClient.post<XraySubscription>('/admin/xray/subscriptions', request)
  return data
}

export async function updateSubscription(
  id: number,
  request: UpdateXraySubscriptionRequest
): Promise<XraySubscription> {
  const { data } = await apiClient.put<XraySubscription>(
    `/admin/xray/subscriptions/${id}`,
    request
  )
  return data
}

export async function deleteSubscription(id: number): Promise<{ message: string }> {
  const { data } = await apiClient.delete<{ message: string }>(`/admin/xray/subscriptions/${id}`)
  return data
}

export async function syncSubscription(id: number): Promise<XraySubscriptionSyncResult> {
  const { data } = await apiClient.post<XraySubscriptionSyncResult>(
    `/admin/xray/subscriptions/${id}/sync`
  )
  return data
}

export async function listNodesBySubscription(subscriptionId: number): Promise<XrayNode[]> {
  const { data } = await apiClient.get<XrayNode[]>(
    `/admin/xray/subscriptions/${subscriptionId}/nodes`
  )
  return data
}

export async function getNode(id: number): Promise<XrayNode> {
  const { data } = await apiClient.get<XrayNode>(`/admin/xray/nodes/${id}`)
  return data
}

export async function listInstances(): Promise<XrayInstance[]> {
  const { data } = await apiClient.get<XrayInstance[]>('/admin/xray/instances')
  return data
}

export async function getInstance(id: number): Promise<XrayInstance> {
  const { data } = await apiClient.get<XrayInstance>(`/admin/xray/instances/${id}`)
  return data
}

export async function createInstance(
  request: CreateXrayInstanceRequest
): Promise<XrayInstance> {
  const { data } = await apiClient.post<XrayInstance>('/admin/xray/instances', request)
  return data
}

export async function updateInstance(
  id: number,
  request: UpdateXrayInstanceRequest
): Promise<XrayInstance> {
  const { data } = await apiClient.put<XrayInstance>(`/admin/xray/instances/${id}`, request)
  return data
}

export async function deleteInstance(id: number): Promise<{ message: string }> {
  const { data } = await apiClient.delete<{ message: string }>(`/admin/xray/instances/${id}`)
  return data
}

export async function startInstance(id: number): Promise<XrayInstance> {
  const { data } = await apiClient.post<XrayInstance>(`/admin/xray/instances/${id}/start`)
  return data
}

export async function stopInstance(id: number): Promise<XrayInstance> {
  const { data } = await apiClient.post<XrayInstance>(`/admin/xray/instances/${id}/stop`)
  return data
}

export async function setDefaultInstance(id: number): Promise<XrayInstance> {
  const { data } = await apiClient.post<XrayInstance>(
    `/admin/xray/instances/${id}/set-default`
  )
  return data
}

export const xrayAPI = {
  listSubscriptions,
  getSubscription,
  createSubscription,
  updateSubscription,
  deleteSubscription,
  syncSubscription,
  listNodesBySubscription,
  getNode,
  listInstances,
  getInstance,
  createInstance,
  updateInstance,
  deleteInstance,
  startInstance,
  stopInstance,
  setDefaultInstance,
}

export default xrayAPI
