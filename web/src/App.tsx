import { FormEvent, useCallback, useEffect, useState } from 'react';
import {
  createItem,
  deleteItem,
  fetchHealthReady,
  HealthReadyStatus,
  Item,
  ItemStatus,
  listItems,
} from './api';
import './App.css';

export function App() {
  const [health, setHealth] = useState<HealthReadyStatus | null>(null);
  const [items, setItems] = useState<Item[]>([]);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [status, setStatus] = useState<ItemStatus>('active');

  const refreshHealth = useCallback(async () => {
    const next = await fetchHealthReady();
    setHealth(next);
  }, []);

  const refreshItems = useCallback(async () => {
    setError(null);
    try {
      const data = await listItems();
      setItems(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch items');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refreshHealth();
    void refreshItems();

    const timer = window.setInterval(() => {
      void refreshHealth();
    }, 15000);

    return () => window.clearInterval(timer);
  }, [refreshHealth, refreshItems]);

  async function handleCreate(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const trimmedName = name.trim();
    if (!trimmedName) {
      setError('Name is required.');
      return;
    }

    setSubmitting(true);
    setError(null);
    try {
      const created = await createItem({
        name: trimmedName,
        description: description.trim(),
        status,
      });
      setItems((prev) => [created, ...prev]);
      setName('');
      setDescription('');
      setStatus('active');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create item');
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(id: string) {
    setDeletingId(id);
    setError(null);
    try {
      await deleteItem(id);
      setItems((prev) => prev.filter((item) => item.id !== id));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete item');
    } finally {
      setDeletingId(null);
    }
  }

  const badgeLabel = health === null ? 'Checking...' : health.healthy ? 'Healthy' : 'Down';
  const badgeClass =
    health === null ? 'badge badge--pending' : health.healthy ? 'badge badge--healthy' : 'badge badge--down';

  return (
    <main className="container">
      <header className="header">
        <div>
          <h1>Items</h1>
          <p className="subtitle">HA Three-Tier Application</p>
        </div>
        <div className="status-group">
          <span className={badgeClass} data-testid="backend-status">
            Backend: {badgeLabel}
          </span>
          {health?.instanceId && <span className="meta">Instance: {health.instanceId}</span>}
          <button type="button" className="btn btn--secondary" onClick={() => void refreshHealth()}>
            Check Health
          </button>
        </div>
      </header>

      <section className="card">
        <h2>Create Item</h2>
        <form className="form" onSubmit={(e) => void handleCreate(e)}>
          <div className="form-row">
            <label htmlFor="item-name">Name</label>
            <input
              id="item-name"
              type="text"
              maxLength={120}
              required
              placeholder="e.g. Provision VPC"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>

          <div className="form-row">
            <label htmlFor="item-description">Description</label>
            <input
              id="item-description"
              type="text"
              maxLength={1000}
              placeholder="Optional description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>

          <div className="form-row">
            <label htmlFor="item-status">Status</label>
            <select
              id="item-status"
              value={status}
              onChange={(e) => setStatus(e.target.value as ItemStatus)}
            >
              <option value="active">active</option>
              <option value="pending">pending</option>
              <option value="completed">completed</option>
            </select>
          </div>

          <button type="submit" className="btn btn--primary" disabled={submitting}>
            {submitting ? 'Creating...' : 'Add Item'}
          </button>
        </form>
      </section>

      {error && (
        <div className="alert" role="alert">
          {error}
        </div>
      )}

      <section className="card">
        <div className="list-header">
          <h2>Items ({items.length})</h2>
          <button type="button" className="btn btn--secondary" onClick={() => void refreshItems()}>
            Refresh
          </button>
        </div>

        {loading ? (
          <p className="muted">Loading items...</p>
        ) : items.length === 0 ? (
          <p className="muted">No items yet. Create one above.</p>
        ) : (
          <ul className="item-list">
            {items.map((item) => (
              <li key={item.id} className="item-row">
                <div className="item-info">
                  <div className="item-title-row">
                    <strong>{item.name}</strong>
                    <span className="status-pill">{item.status}</span>
                  </div>
                  {item.description && <p className="item-desc">{item.description}</p>}
                  <span className="meta">
                    {new Date(item.created_at).toLocaleString()}
                  </span>
                </div>
                <button
                  type="button"
                  className="btn btn--danger"
                  disabled={deletingId === item.id}
                  onClick={() => void handleDelete(item.id)}
                >
                  {deletingId === item.id ? 'Deleting...' : 'Delete'}
                </button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}

export default App;
