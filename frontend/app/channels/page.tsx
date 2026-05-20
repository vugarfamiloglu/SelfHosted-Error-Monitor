'use client';

import { useEffect, useState } from 'react';
import { Plus, Trash2 } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { ChannelType, NotificationChannel } from '@/lib/types';

const TYPES: { value: ChannelType; label: string; fields: { key: string; label: string; placeholder?: string }[] }[] = [
  { value: 'email',    label: 'Email',    fields: [{ key: 'to', label: 'Email address', placeholder: 'you@example.com' }] },
  { value: 'slack',    label: 'Slack',    fields: [{ key: 'webhook_url', label: 'Incoming webhook URL', placeholder: 'https://hooks.slack.com/...' }] },
  { value: 'telegram', label: 'Telegram', fields: [
    { key: 'bot_token', label: 'Bot token', placeholder: '123456:ABC...' },
    { key: 'chat_id',   label: 'Chat ID',   placeholder: '-1001234567890' },
  ]},
  { value: 'webhook',  label: 'Generic webhook', fields: [
    { key: 'url',    label: 'URL',    placeholder: 'https://your-service/alerts' },
    { key: 'secret', label: 'Shared secret (sent as X-Sentinel-Secret)' },
  ]},
];

export default function ChannelsPage() {
  const [channels, setChannels] = useState<NotificationChannel[]>([]);
  const [creating, setCreating] = useState(false);
  const [type, setType] = useState<ChannelType>('email');
  const [name, setName] = useState('');
  const [config, setConfig] = useState<Record<string, string>>({});
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setChannels(await api.get<NotificationChannel[]>('/api/channels') || []);
  }
  useEffect(() => { load().catch(() => {}); }, []);

  async function create(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      await api.post('/api/channels', { name, type, config, is_active: true });
      setCreating(false); setName(''); setConfig({});
      await load();
    } catch (err: any) { setError(err.message); }
  }

  async function remove(c: NotificationChannel) {
    if (!confirm(`Delete channel "${c.name}"?`)) return;
    await api.del(`/api/channels/${c.id}`);
    await load();
  }

  const fields = TYPES.find((t) => t.value === type)?.fields ?? [];

  return (
    <>
      <Header title="Notification channels" />
      <main className="flex-1 space-y-4 p-6">
        <div className="flex justify-end">
          <button onClick={() => setCreating(!creating)} className="btn-primary">
            <Plus className="h-4 w-4" /> New channel
          </button>
        </div>

        {creating && (
          <form onSubmit={create} className="card space-y-4 p-5">
            {error && <div className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700 dark:border-red-900 dark:bg-red-950 dark:text-red-200">{error}</div>}
            <div className="grid gap-4 md:grid-cols-2">
              <div>
                <label className="label">Type</label>
                <select className="input" value={type}
                  onChange={(e) => { setType(e.target.value as ChannelType); setConfig({}); }}>
                  {TYPES.map((t) => <option key={t.value} value={t.value}>{t.label}</option>)}
                </select>
              </div>
              <div>
                <label className="label">Name</label>
                <input className="input" required value={name} onChange={(e) => setName(e.target.value)}
                  placeholder="On-call Slack" />
              </div>
            </div>
            {fields.map((f) => (
              <div key={f.key}>
                <label className="label">{f.label}</label>
                <input className="input" placeholder={f.placeholder}
                  value={config[f.key] ?? ''}
                  onChange={(e) => setConfig({ ...config, [f.key]: e.target.value })} />
              </div>
            ))}
            <div className="flex justify-end gap-2 border-t border-slate-200 pt-3 dark:border-slate-800">
              <button type="button" onClick={() => setCreating(false)} className="btn-secondary">Cancel</button>
              <button type="submit" className="btn-primary">Create</button>
            </div>
          </form>
        )}

        <div className="card overflow-hidden">
          {channels.length === 0 ? (
            <div className="p-10 text-center text-sm text-slate-500">
              No channels yet. Add one above to start getting alerts.
            </div>
          ) : (
            <table className="w-full text-sm">
              <thead className="bg-slate-50 text-left text-xs uppercase text-slate-500 dark:bg-slate-800/50">
                <tr>
                  <th className="px-4 py-3">Name</th>
                  <th className="px-4 py-3">Type</th>
                  <th className="px-4 py-3">Status</th>
                  <th className="px-4 py-3"></th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-200 dark:divide-slate-800">
                {channels.map((c) => (
                  <tr key={c.id}>
                    <td className="px-4 py-3 font-medium">{c.name}</td>
                    <td className="px-4 py-3 text-xs uppercase text-slate-500">{c.type}</td>
                    <td className="px-4 py-3">
                      <span className={c.is_active ? 'badge-info' : 'badge-ignored'}>
                        {c.is_active ? 'ACTIVE' : 'INACTIVE'}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-right">
                      <button onClick={() => remove(c)} className="btn-ghost">
                        <Trash2 className="h-4 w-4 text-red-500" />
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </main>
    </>
  );
}
