'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Copy, Key, Plus, RefreshCw, Trash2 } from 'lucide-react';
import Header from '@/components/Header';
import { api, API_BASE } from '@/lib/api';
import type { NotificationChannel, Platform, Project } from '@/lib/types';
import { compactNumber, timeAgo } from '@/lib/format';

const PLATFORMS: Platform[] = ['javascript', 'node', 'python', 'go', 'other'];

export default function ProjectsPage() {
  const [projects, setProjects] = useState<Project[]>([]);
  const [channels, setChannels] = useState<NotificationChannel[]>([]);
  const [creating, setCreating] = useState(false);
  const [name, setName] = useState('');
  const [platform, setPlatform] = useState<Platform>('javascript');
  const [selectedChannels, setSelectedChannels] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    const [p, c] = await Promise.all([
      api.get<Project[]>('/api/projects'),
      api.get<NotificationChannel[]>('/api/channels').catch(() => []),
    ]);
    setProjects(p || []);
    setChannels(c || []);
  }
  useEffect(() => { load().catch(() => {}); }, []);

  async function create(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      await api.post('/api/projects', { name, platform, notification_channel_ids: selectedChannels });
      setCreating(false);
      setName(''); setSelectedChannels([]);
      await load();
    } catch (err: any) { setError(err.message); }
  }

  async function rotate(p: Project) {
    if (!confirm(`Rotate the public key for "${p.name}"? Existing SDK installations will stop working until updated.`)) return;
    await api.post(`/api/projects/${p.id}/rotate-key`);
    await load();
  }

  async function remove(p: Project) {
    if (!confirm(`Delete "${p.name}" and ALL its events? This is permanent.`)) return;
    await api.del(`/api/projects/${p.id}`);
    await load();
  }

  function copyDsn(p: Project) {
    const dsn = `${API_BASE}/api/ingest/${p.public_key}`;
    navigator.clipboard.writeText(dsn).then(() => alert('DSN copied.'));
  }

  return (
    <>
      <Header title="Projects" />
      <main className="flex-1 space-y-4 p-6">
        <div className="flex justify-end">
          <button onClick={() => setCreating(!creating)} className="btn-primary">
            <Plus className="h-4 w-4" /> New project
          </button>
        </div>

        {creating && (
          <form onSubmit={create} className="card space-y-4 p-5">
            {error && <div className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700 dark:border-red-900 dark:bg-red-950 dark:text-red-200">{error}</div>}
            <div className="grid gap-4 md:grid-cols-2">
              <div>
                <label className="label">Name</label>
                <input className="input" required value={name} onChange={(e) => setName(e.target.value)}
                  placeholder="my-web-app" />
              </div>
              <div>
                <label className="label">Platform</label>
                <select className="input" value={platform} onChange={(e) => setPlatform(e.target.value as Platform)}>
                  {PLATFORMS.map((p) => <option key={p}>{p}</option>)}
                </select>
              </div>
            </div>
            <div>
              <label className="label">Notification channels (optional)</label>
              {channels.length === 0 ? (
                <p className="text-sm text-slate-500">
                  None configured yet. <Link href="/channels" className="text-brand-500 hover:underline">Add a channel</Link>
                </p>
              ) : (
                <div className="flex flex-wrap gap-2">
                  {channels.map((c) => {
                    const sel = selectedChannels.includes(c.id);
                    return (
                      <button type="button" key={c.id}
                        onClick={() => setSelectedChannels(p => sel ? p.filter(x => x !== c.id) : [...p, c.id])}
                        className={`rounded-full border px-3 py-1 text-xs transition-colors ${
                          sel ? 'border-brand-500 bg-brand-500 text-white'
                              : 'border-slate-300 hover:bg-slate-100 dark:border-slate-700 dark:hover:bg-slate-800'
                        }`}>
                        {c.name} <span className="opacity-70">· {c.type}</span>
                      </button>
                    );
                  })}
                </div>
              )}
            </div>
            <div className="flex justify-end gap-2 border-t border-slate-200 pt-3 dark:border-slate-800">
              <button type="button" onClick={() => setCreating(false)} className="btn-secondary">Cancel</button>
              <button type="submit" className="btn-primary">Create</button>
            </div>
          </form>
        )}

        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {projects.length === 0 && !creating && (
            <div className="card col-span-full p-10 text-center text-sm text-slate-500">
              No projects yet. Click <strong>New project</strong> above to get a DSN and start ingesting events.
            </div>
          )}
          {projects.map((p) => (
            <div key={p.id} className="card p-5">
              <div className="flex items-start justify-between">
                <div>
                  <h3 className="font-semibold">{p.name}</h3>
                  <p className="text-xs text-slate-500">{p.slug} · {p.platform}</p>
                </div>
                <div className="text-right text-xs">
                  <div>{compactNumber(p.events_last_24h ?? 0)} events / 24h</div>
                  <div className="text-brand-500">{p.open_issues ?? 0} open</div>
                </div>
              </div>

              <div className="mt-4 rounded-lg bg-slate-100 px-3 py-2 dark:bg-slate-800/50">
                <div className="flex items-center gap-2 text-xs uppercase tracking-wide text-slate-500">
                  <Key className="h-3 w-3" /> Public key
                </div>
                <div className="mt-1 break-all font-mono text-xs">{p.public_key}</div>
              </div>

              <div className="mt-4 flex flex-wrap items-center gap-2">
                <Link href={`/issues?project=${p.id}`} className="btn-secondary text-xs">View issues</Link>
                <button onClick={() => copyDsn(p)} className="btn-secondary text-xs">
                  <Copy className="h-3 w-3" /> Copy DSN
                </button>
                <button onClick={() => rotate(p)} className="btn-ghost text-xs" title="Rotate key">
                  <RefreshCw className="h-3 w-3" />
                </button>
                <button onClick={() => remove(p)} className="btn-ghost text-xs text-red-500" title="Delete">
                  <Trash2 className="h-3 w-3" />
                </button>
              </div>

              <p className="mt-3 text-[10px] text-slate-500">Created {timeAgo(p.created_at)}</p>
            </div>
          ))}
        </div>
      </main>
    </>
  );
}
