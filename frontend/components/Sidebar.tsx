'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { AlertTriangle, Bell, FolderTree, LayoutDashboard, ListChecks, Settings } from 'lucide-react';
import clsx from 'clsx';

const items = [
  { href: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { href: '/issues',    label: 'Issues',    icon: ListChecks },
  { href: '/projects',  label: 'Projects',  icon: FolderTree },
  { href: '/channels',  label: 'Channels',  icon: Bell },
  { href: '/settings',  label: 'Settings',  icon: Settings },
];

export default function Sidebar() {
  const pathname = usePathname();
  return (
    <aside className="hidden w-60 shrink-0 border-r border-slate-200 bg-white px-3 py-4 dark:border-slate-800 dark:bg-slate-900 md:flex md:flex-col">
      <Link href="/dashboard" className="mb-6 flex items-center gap-2 px-2 text-lg font-bold">
        <AlertTriangle className="h-5 w-5 text-brand-500" /> Sentinel
      </Link>
      <nav className="flex-1 space-y-1">
        {items.map((it) => {
          const active = pathname === it.href || pathname?.startsWith(it.href + '/');
          const Icon = it.icon;
          return (
            <Link key={it.href} href={it.href}
              className={clsx(
                'flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors',
                active
                  ? 'bg-brand-50 text-brand-700 dark:bg-brand-900/40 dark:text-brand-300'
                  : 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'
              )}>
              <Icon className="h-4 w-4" />
              {it.label}
            </Link>
          );
        })}
      </nav>
      <div className="rounded-lg bg-slate-50 px-3 py-3 text-xs text-slate-500 dark:bg-slate-800/50 dark:text-slate-400">
        Sentinel v1.0
      </div>
    </aside>
  );
}
