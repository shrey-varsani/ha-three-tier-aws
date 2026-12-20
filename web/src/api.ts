export type ItemStatus = 'pending' | 'active' | 'completed';

export interface Item {
  id: string;
  name: string;
  description: string;
  status: ItemStatus;
  created_at: string;
  updated_at: string;
}

export interface CreateItemInput {
  name: string;
  description?: string;
  status?: ItemStatus;
}

export interface HealthReadyStatus {
  healthy: boolean;
  instanceId?: string;
  dbStatus?: string;
  latencyMs?: number;
}

interface SuccessEnvelope<T> {
  data: T;
  request_id?: string;
  instance_id?: string;
}

interface ErrorEnvelope {
  error?: {
    code?: string;
    message?: string;
  };
}

interface ListItemsPayload {
  items: Item[];
  total: number;
  limit: number;
  offset: number;
}

interface HealthReadyResponse {
  status?: string;
  instance_id?: string;
  checks?: {
    database?: {
      status?: string;
      latency_ms?: number;
    };
  };
}

async function readErrorMessage(res: Response, fallback: string): Promise<string> {
  try {
    const body = (await res.json()) as ErrorEnvelope;
    if (body?.error?.message) {
      return body.error.message;
    }
  } catch {
    // Ignore JSON parse failure and fall back to status text.
  }
  return `${fallback} (HTTP ${res.status})`;
}

export async function fetchHealthReady(): Promise<HealthReadyStatus> {
  try {
    const res = await fetch('/health/ready', {
      headers: { Accept: 'application/json' },
    });
    const body = (await res.json()) as HealthReadyResponse;
    return {
      healthy: res.ok && body.status === 'healthy',
      instanceId: body.instance_id,
      dbStatus: body.checks?.database?.status,
      latencyMs: body.checks?.database?.latency_ms,
    };
  } catch {
    return { healthy: false };
  }
}

export async function listItems(): Promise<Item[]> {
  const res = await fetch('/api/items', {
    headers: { Accept: 'application/json' },
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res, 'Failed to load items'));
  }
  const body = (await res.json()) as SuccessEnvelope<ListItemsPayload>;
  return body.data?.items ?? [];
}

export async function createItem(input: CreateItemInput): Promise<Item> {
  const res = await fetch('/api/items', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'application/json',
    },
    body: JSON.stringify(input),
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res, 'Failed to create item'));
  }
  const body = (await res.json()) as SuccessEnvelope<Item>;
  return body.data;
}

export async function deleteItem(id: string): Promise<void> {
  const res = await fetch(`/api/items/${encodeURIComponent(id)}`, {
    method: 'DELETE',
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res, 'Failed to delete item'));
  }
}
