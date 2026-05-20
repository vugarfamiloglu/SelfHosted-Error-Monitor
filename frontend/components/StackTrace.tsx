'use client';

import { ChevronDown, ChevronRight } from 'lucide-react';
import { useState } from 'react';
import type { StackFrame } from '@/lib/types';
import clsx from 'clsx';

export default function StackTrace({ frames }: { frames: StackFrame[] }) {
  if (!frames || frames.length === 0) {
    return <p className="text-sm text-slate-500">No stack trace.</p>;
  }
  return (
    <ol className="divide-y divide-slate-200 dark:divide-slate-800">
      {frames.map((f, i) => <Frame key={i} frame={f} defaultOpen={f.in_app && i < 3} />)}
    </ol>
  );
}

function Frame({ frame, defaultOpen }: { frame: StackFrame; defaultOpen: boolean }) {
  const [open, setOpen] = useState(defaultOpen);
  const inApp = frame.in_app;
  return (
    <li className={clsx(inApp ? 'bg-amber-50/40 dark:bg-amber-950/20' : '')}>
      <button onClick={() => setOpen(!open)} className="flex w-full items-center gap-2 px-4 py-2 text-left text-sm hover:bg-slate-50 dark:hover:bg-slate-800/40">
        {open ? <ChevronDown className="h-3 w-3" /> : <ChevronRight className="h-3 w-3" />}
        <code className="font-mono text-xs">
          <span className={clsx(inApp ? 'text-amber-700 dark:text-amber-300' : 'text-slate-500')}>
            {frame.function || '<anonymous>'}
          </span>
          <span className="text-slate-500"> at </span>
          <span className="text-slate-700 dark:text-slate-300">{frame.filename}</span>
          {frame.lineno > 0 && (
            <span className="text-slate-500">:{frame.lineno}{frame.colno > 0 ? ':' + frame.colno : ''}</span>
          )}
        </code>
        {inApp && (
          <span className="ml-auto rounded bg-amber-100 px-1.5 py-0.5 text-[10px] font-semibold uppercase text-amber-700 dark:bg-amber-900/40 dark:text-amber-300">
            in-app
          </span>
        )}
      </button>
      {open && frame.context_line && (
        <pre className="overflow-x-auto bg-slate-100 px-12 py-2 font-mono text-xs text-slate-700 dark:bg-slate-800/50 dark:text-slate-300">
          {frame.context_line.trim()}
        </pre>
      )}
    </li>
  );
}
