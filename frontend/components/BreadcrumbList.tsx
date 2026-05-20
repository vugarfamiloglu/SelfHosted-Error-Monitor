'use client';

import { ChevronsRight, Globe, MousePointer2, Terminal, User as UserIcon } from 'lucide-react';
import type { Breadcrumb } from '@/lib/types';
import { formatTime } from '@/lib/format';

function icon(cat: string) {
  switch (cat) {
    case 'navigation': return <ChevronsRight className="h-3.5 w-3.5" />;
    case 'http':
    case 'fetch':     return <Globe className="h-3.5 w-3.5" />;
    case 'console':   return <Terminal className="h-3.5 w-3.5" />;
    case 'ui':
    case 'click':     return <MousePointer2 className="h-3.5 w-3.5" />;
    case 'user':      return <UserIcon className="h-3.5 w-3.5" />;
    default:          return <ChevronsRight className="h-3.5 w-3.5" />;
  }
}

export default function BreadcrumbList({ items }: { items: Breadcrumb[] }) {
  if (!items || items.length === 0) {
    return <p className="text-sm text-slate-500">No breadcrumbs.</p>;
  }
  return (
    <ol className="space-y-1 text-xs">
      {items.map((b, i) => (
        <li key={i} className="flex items-start gap-2 rounded-lg border border-slate-200 px-3 py-2 dark:border-slate-800">
          <span className="mt-0.5 text-slate-400">{icon(b.category)}</span>
          <div className="min-w-0 flex-1">
            <div className="flex items-center justify-between gap-2">
              <span className="font-medium uppercase text-slate-500">{b.category}</span>
              <span className="text-[10px] text-slate-400">{formatTime(b.timestamp)}</span>
            </div>
            {b.message && <div className="mt-0.5">{b.message}</div>}
            {b.data && Object.keys(b.data).length > 0 && (
              <pre className="mt-1 overflow-x-auto rounded bg-slate-100 p-1 font-mono text-[10px] dark:bg-slate-800/50">
                {JSON.stringify(b.data, null, 0)}
              </pre>
            )}
          </div>
        </li>
      ))}
    </ol>
  );
}
