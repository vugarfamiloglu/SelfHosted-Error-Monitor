'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { AlertTriangle, CheckCircle2, EyeOff, FolderTree, Hash, Zap } from 'lucide-react';
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { DashboardStats, TimelinePoint } from '@/lib/types';
import { compactNumber } from '@/lib/format';

export default function DashboardPage() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [timeline, setTimeline] = useState<TimelinePoint[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let alive = true;
    async function load() {
      try {
        const [s, t] = await Promise.all([
          api.get<DashboardStats>('/api/dashboard/stats'),
          api.get<TimelinePoint[]>('/api/dashboard/timeline?days=14'),
        ]);
        if (!alive) return;
        setStats(s);
        setTimeline(t || []);
      } finally { if (alive) setLoading(false); }
    }
    load();
    const t = setInterval(load, 15000);
    return () => { alive = false; clearInterval(t); };
  }, []);

  return (
    <>
      <Header title="Dashboard" />
      <main className="flex-1 space-y-6 p-6">
        {loading && !stats && <div className="text-sm text-slate-500">Loading...</div>}

        {stats && (
          <section className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
            <Stat icon={<AlertTriangle className="h-5 w-5 text-brand-500" />} label="Open issues"
              value={compactNumber(stats.open_issues)}
              sub={`${stats.resolved_issues} resolved · ${stats.ignored_issues} ignored`} />
            <Stat icon={<Zap className="h-5 w-5 text-blue-500" />} label="Events (24h)"
              value={compactNumber(stats.events_last_24h)} sub="raw events ingested" />
            <Stat icon={<Hash className="h-5 w-5 text-violet-500" />} label="Unique errors (24h)"
              value={compactNumber(stats.unique_errors_24h)} sub="distinct fingerprints" />
            <Stat icon={<FolderTree className="h-5 w-5 text-emerald-500" />} label="Projects"
              value={String(stats.total_projects)} sub={`${compactNumber(stats.events_last_7_days)} events (7d)`} />
          </section>
        )}

        <section className="card p-5">
          <div className="mb-2 flex items-center justify-between">
            <h2 className="text-sm font-semibold">Events — last 14 days</h2>
            <Link href="/issues" className="text-xs text-brand-500 hover:underline">View issues →</Link>
          </div>
          {timeline.length === 0 ? (
            <div className="flex h-60 items-center justify-center text-sm text-slate-500">
              No events yet. Install the SDK in your app to start receiving data.
            </div>
          ) : (
            <ResponsiveContainer width="100%" height={240}>
              <AreaChart data={timeline}>
                <defs>
                  <linearGradient id="g-total" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="#60a5fa" stopOpacity={0.4} />
                    <stop offset="100%" stopColor="#60a5fa" stopOpacity={0} />
                  </linearGradient>
                  <linearGradient id="g-errors" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="#ef4444" stopOpacity={0.5} />
                    <stop offset="100%" stopColor="#ef4444" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#374151" opacity={0.2} />
                <XAxis dataKey="day" tick={{ fontSize: 11, fill: '#94a3b8' }}
                  tickFormatter={(v) => v?.slice(5) ?? ''} />
                <YAxis tick={{ fontSize: 11, fill: '#94a3b8' }} />
                <Tooltip contentStyle={{ background: '#0f172a', border: '1px solid #1e293b', borderRadius: 8, fontSize: 12 }} />
                <Area type="monotone" dataKey="total" stroke="#60a5fa" strokeWidth={2} fill="url(#g-total)" />
                <Area type="monotone" dataKey="errors" stroke="#ef4444" strokeWidth={2} fill="url(#g-errors)" />
              </AreaChart>
            </ResponsiveContainer>
          )}
        </section>
      </main>
    </>
  );
}

function Stat({ icon, label, value, sub }: { icon: React.ReactNode; label: string; value: string; sub?: string }) {
  return (
    <div className="card p-5">
      <div className="flex items-center gap-2 text-sm font-medium text-slate-500">{icon}{label}</div>
      <div className="mt-2 text-3xl font-bold">{value}</div>
      {sub && <div className="mt-1 text-xs text-slate-500">{sub}</div>}
    </div>
  );
}
