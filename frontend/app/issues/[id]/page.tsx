'use client';

import { useEffect, useState } from 'react';
import { useParams } from 'next/navigation';
import Link from 'next/link';
import { Check, ChevronLeft, EyeOff, RotateCcw } from 'lucide-react';
import Header from '@/components/Header';
import StackTrace from '@/components/StackTrace';
import BreadcrumbList from '@/components/BreadcrumbList';
import AiExplanationPanel from '@/components/AiExplanation';
import { api } from '@/lib/api';
import type { Event, Issue, IssueStatus } from '@/lib/types';
import { compactNumber, formatTime, levelClass, timeAgo } from '@/lib/format';

export default function IssueDetailPage() {
  const params = useParams<{ id: string }>();
  const [issue, setIssue] = useState<Issue | null>(null);
  const [events, setEvents] = useState<Event[]>([]);
  const [eventIdx, setEventIdx] = useState(0);

  async function load() {
    const [i, ev] = await Promise.all([
      api.get<Issue>(`/api/issues/${params.id}`),
      api.get<Event[]>(`/api/issues/${params.id}/events?limit=25`),
    ]);
    setIssue(i);
    setEvents(ev || []);
  }
  useEffect(() => { load().catch(() => {}); }, [params.id]);

  async function setStatus(status: IssueStatus) {
    if (!issue) return;
    const updated = await api.patch<Issue>(`/api/issues/${issue.id}`, { status });
    setIssue(updated);
  }

  if (!issue) {
    return (
      <>
        <Header title="Issue" />
        <main className="p-6 text-sm text-slate-500">Loading...</main>
      </>
    );
  }

  const current = events[eventIdx];

  return (
    <>
      <Header title={issue.title.slice(0, 80)}>
        <span className={levelClass(issue.level)}>{issue.level.toUpperCase()}</span>
      </Header>
      <main className="flex-1 space-y-4 p-6">
        <div className="flex items-center justify-between">
          <Link href="/issues" className="inline-flex items-center gap-1 text-sm text-slate-500 hover:text-slate-300">
            <ChevronLeft className="h-4 w-4" /> All issues
          </Link>
          <div className="flex items-center gap-2">
            {issue.status === 'unresolved' ? (
              <>
                <button onClick={() => setStatus('resolved')} className="btn-secondary">
                  <Check className="h-4 w-4" /> Resolve
                </button>
                <button onClick={() => setStatus('ignored')} className="btn-ghost">
                  <EyeOff className="h-4 w-4" /> Ignore
                </button>
              </>
            ) : (
              <button onClick={() => setStatus('unresolved')} className="btn-secondary">
                <RotateCcw className="h-4 w-4" /> Reopen
              </button>
            )}
          </div>
        </div>

        <section className="card p-5">
          <h1 className="text-lg font-bold">{issue.title}</h1>
          <p className="mt-1 text-sm text-slate-500">{issue.culprit}</p>
          <div className="mt-3 grid gap-3 text-xs text-slate-500 md:grid-cols-4">
            <div>Project: <span className="text-slate-700 dark:text-slate-300">{issue.project_name}</span></div>
            <div>Events: <span className="text-slate-700 dark:text-slate-300">{compactNumber(issue.event_count)}</span></div>
            <div>First seen: <span className="text-slate-700 dark:text-slate-300" title={issue.first_seen}>{timeAgo(issue.first_seen)}</span></div>
            <div>Last seen: <span className="text-slate-700 dark:text-slate-300" title={issue.last_seen}>{timeAgo(issue.last_seen)}</span></div>
          </div>
        </section>

        <AiExplanationPanel issueId={issue.id} />

        {events.length > 1 && (
          <div className="card flex items-center gap-2 p-3 text-xs">
            <span className="font-medium">Event:</span>
            <select className="input w-auto py-1" value={eventIdx}
              onChange={(e) => setEventIdx(Number(e.target.value))}>
              {events.map((ev, i) => (
                <option key={ev.id} value={i}>
                  #{events.length - i} · {formatTime(ev.occurred_at)} {ev.release ? `· ${ev.release}` : ''}
                </option>
              ))}
            </select>
          </div>
        )}

        {current && (
          <>
            <section className="card p-5">
              <h2 className="mb-3 text-sm font-semibold">Stack trace</h2>
              <StackTrace frames={current.stacktrace ?? []} />
            </section>

            <section className="card p-5">
              <h2 className="mb-3 text-sm font-semibold">Breadcrumbs</h2>
              <BreadcrumbList items={current.breadcrumbs ?? []} />
            </section>

            <section className="card p-5">
              <h2 className="mb-3 text-sm font-semibold">Context</h2>
              <div className="grid gap-3 text-xs md:grid-cols-2">
                <KeyVals title="Tags" obj={current.tags ?? {}} />
                <KeyVals title="User" obj={current.user ?? {}} />
                <KeyVals title="Environment" obj={{
                  platform: current.platform,
                  release: current.release ?? '—',
                  environment: current.environment ?? '—',
                }} />
                <KeyVals title="Extra" obj={current.extra ?? {}} />
              </div>
            </section>
          </>
        )}
      </main>
    </>
  );
}

function KeyVals({ title, obj }: { title: string; obj: Record<string, any> }) {
  const entries = Object.entries(obj).filter(([, v]) => v !== '' && v !== null && v !== undefined);
  return (
    <div className="rounded-lg border border-slate-200 p-3 dark:border-slate-800">
      <div className="mb-2 text-[10px] font-semibold uppercase text-slate-500">{title}</div>
      {entries.length === 0 ? (
        <p className="text-xs text-slate-400">—</p>
      ) : (
        <dl className="space-y-1">
          {entries.map(([k, v]) => (
            <div key={k} className="flex items-start gap-2">
              <dt className="w-24 shrink-0 font-mono text-[11px] text-slate-500">{k}</dt>
              <dd className="font-mono text-[11px] text-slate-700 dark:text-slate-300 break-all">
                {typeof v === 'object' ? JSON.stringify(v) : String(v)}
              </dd>
            </div>
          ))}
        </dl>
      )}
    </div>
  );
}
