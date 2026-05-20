'use client';

import { useEffect, useState } from 'react';
import Header from '@/components/Header';
import { api, API_BASE } from '@/lib/api';
import type { User } from '@/lib/types';

export default function SettingsPage() {
  const [user, setUser] = useState<User | null>(null);
  useEffect(() => { api.get<User>('/api/me').then(setUser).catch(() => {}); }, []);

  return (
    <>
      <Header title="Settings" />
      <main className="flex-1 space-y-4 p-6">
        <section className="card max-w-2xl p-6">
          <h2 className="mb-4 text-sm font-semibold">Account</h2>
          {user ? (
            <dl className="grid gap-3 text-sm">
              <Row label="Name" value={user.name || '—'} />
              <Row label="Email" value={user.email} />
              <Row label="Role" value={user.role.toUpperCase()} />
              <Row label="Created" value={new Date(user.created_at).toLocaleString()} />
            </dl>
          ) : <p className="text-sm text-slate-500">Loading...</p>}
        </section>

        <section className="card max-w-2xl p-6">
          <h2 className="mb-2 text-sm font-semibold">SDK ingest endpoint</h2>
          <p className="text-sm text-slate-500">
            Your SDKs should POST events to:
          </p>
          <code className="mt-2 block break-all rounded-lg bg-slate-100 px-3 py-2 text-xs dark:bg-slate-800">
            {API_BASE}/api/ingest/&lt;project-public-key&gt;
          </code>
          <p className="mt-2 text-xs text-slate-500">
            Find the public key for each project in the <strong>Projects</strong> page.
          </p>
        </section>
      </main>
    </>
  );
}

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex justify-between border-b border-slate-200 py-2 dark:border-slate-800">
      <dt className="text-slate-500">{label}</dt>
      <dd className="font-medium">{value}</dd>
    </div>
  );
}
