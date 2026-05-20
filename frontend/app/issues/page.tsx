'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { Search } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { Issue, IssueStatus, Project } from '@/lib/types';
import { compactNumber, levelClass, timeAgo } from '@/lib/format';
import clsx from 'clsx';

const STATUSES: { value: IssueStatus | 'all'; label: string }[] = [
  { value: 'unresolved', label: 'Unresolved' },
  { value: 'resolved',   label: 'Resolved' },
  { value: 'ignored',    label: 'Ignored' },
  { value: 'all',        label: 'All' },
];

export default function IssuesPage() {
  const params = useSearchParams();
  const initialProject = params.get('project') ?? '';
  const [issues, setIssues] = useState<Issue[]>([]);
  const [projects, setProjects] = useState<Project[]>([]);
  const [status, setStatus] = useState<IssueStatus | 'all'>('unresolved');
  const [projectId, setProjectId] = useState(initialProject);
  const [q, setQ] = useState('');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get<Project[]>('/api/projects').then(setProjects).catch(() => {});
  }, []);

  useEffect(() => {
    let alive = true;
    setLoading(true);
    const query = new URLSearchParams();
    if (status !== 'all') query.set('status', status);
    if (projectId) query.set('project', projectId);
    if (q) query.set('q', q);
    query.set('limit', '100');
    api.get<Issue[]>(`/api/issues?${query.toString()}`)
      .then((data) => { if (alive) setIssues(data || []); })
      .finally(() => { if (alive) setLoading(false); });
    return () => { alive = false; };
  }, [status, projectId, q]);

  return (
    <>
      <Header title="Issues" />
      <main className="flex-1 space-y-4 p-6">
        <div className="card flex flex-wrap items-center gap-2 p-3">
          {STATUSES.map((s) => (
            <button key={s.value} onClick={() => setStatus(s.value)}
              className={clsx(
                'rounded-full px-3 py-1 text-xs font-medium transition-colors',
                status === s.value
                  ? 'bg-brand-600 text-white'
                  : 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700'
              )}>{s.label}</button>
          ))}
          <select className="input ml-2 w-48" value={projectId} onChange={(e) => setProjectId(e.target.value)}>
            <option value="">All projects</option>
            {projects.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
          </select>
          <div className="relative ml-auto flex-1 max-w-xs">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <input className="input pl-9" placeholder="Search title or culprit..." value={q}
              onChange={(e) => setQ(e.target.value)} />
          </div>
        </div>

        <div className="card overflow-hidden">
          {loading ? (
            <div className="p-10 text-center text-sm text-slate-500">Loading...</div>
          ) : issues.length === 0 ? (
            <div className="p-16 text-center text-sm text-slate-500">
              No issues match these filters. {status === 'unresolved' && '🎉'}
            </div>
          ) : (
            <ul className="divide-y divide-slate-200 dark:divide-slate-800">
              {issues.map((iss) => (
                <li key={iss.id}>
                  <Link href={`/issues/${iss.id}`}
                    className="block px-5 py-3 transition-colors hover:bg-slate-50 dark:hover:bg-slate-800/30">
                    <div className="flex items-start justify-between gap-4">
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center gap-2">
                          <span className={levelClass(iss.level)}>{iss.level.toUpperCase()}</span>
                          {iss.status !== 'unresolved' && (
                            <span className={iss.status === 'resolved' ? 'badge-resolved' : 'badge-ignored'}>
                              {iss.status.toUpperCase()}
                            </span>
                          )}
                          <span className="text-xs text-slate-500">· {iss.project_name}</span>
                        </div>
                        <div className="mt-1 truncate font-semibold">{iss.title}</div>
                        <div className="mt-0.5 truncate text-xs text-slate-500">{iss.culprit}</div>
                      </div>
                      <div className="shrink-0 text-right text-xs text-slate-500">
                        <div className="font-mono text-lg font-bold text-slate-700 dark:text-slate-200">
                          {compactNumber(iss.event_count)}
                        </div>
                        <div>events</div>
                        <div className="mt-1" title={iss.last_seen}>{timeAgo(iss.last_seen)}</div>
                      </div>
                    </div>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
      </main>
    </>
  );
}
