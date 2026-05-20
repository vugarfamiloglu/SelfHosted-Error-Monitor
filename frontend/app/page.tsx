'use client';

import Link from 'next/link';
import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { Activity, AlertTriangle, Bell, FolderTree, Sparkles, Zap } from 'lucide-react';
import { getToken } from '@/lib/auth';

export default function Landing() {
  const router = useRouter();
  useEffect(() => { if (getToken()) router.replace('/dashboard'); }, [router]);

  return (
    <main className="min-h-screen bg-gradient-to-b from-slate-950 via-slate-900 to-slate-950 text-slate-100">
      <header className="container mx-auto flex items-center justify-between px-6 py-6">
        <div className="flex items-center gap-2 text-xl font-bold">
          <AlertTriangle className="h-6 w-6 text-brand-500" /> Sentinel
        </div>
        <nav className="flex items-center gap-3">
          <Link href="/login" className="btn-ghost text-slate-200 hover:text-white">Sign in</Link>
          <Link href="/register" className="btn-primary">Get started</Link>
        </nav>
      </header>

      <section className="container mx-auto px-6 pb-16 pt-12 text-center">
        <h1 className="mx-auto max-w-3xl text-4xl font-extrabold tracking-tight md:text-6xl">
          The crash hit production.{' '}
          <span className="bg-gradient-to-r from-brand-400 to-orange-300 bg-clip-text text-transparent">
            You knew first.
          </span>
        </h1>
        <p className="mx-auto mt-6 max-w-2xl text-lg text-slate-300">
          Drop the Sentinel SDK into your app. Exceptions stream to a Go server, get grouped by
          fingerprint, and land on a clean dashboard with stack traces, breadcrumbs, and optional
          AI explanations. Self-hosted, MIT-licensed, no surveillance.
        </p>
        <div className="mt-8 flex items-center justify-center gap-3">
          <Link href="/register" className="btn-primary text-base">Start tracking</Link>
          <a href="#how" className="btn-secondary text-base">How it works</a>
        </div>
      </section>

      <section id="how" className="container mx-auto grid gap-6 px-6 pb-20 md:grid-cols-3">
        <Feature icon={<Zap className="h-6 w-6" />} title="Tiny SDK, instant ingest"
          desc="The JavaScript SDK is under 10 KB and zero-dependency. One init call and crashes flow to your server in real time." />
        <Feature icon={<FolderTree className="h-6 w-6" />} title="Smart grouping"
          desc="Fingerprint = error type + topmost in-app frame. Same bug across thousands of users collapses into one Issue." />
        <Feature icon={<Activity className="h-6 w-6" />} title="Stack + breadcrumbs"
          desc="Every event ships its full stack trace plus the navigation, network, and console events that led up to it." />
        <Feature icon={<Bell className="h-6 w-6" />} title="Notifications"
          desc="Email, Slack, Telegram, or webhook. Fires on new issues and traffic bursts. Throttled so it never spams." />
        <Feature icon={<Sparkles className="h-6 w-6" />} title="AI explanations"
          desc="Click 'Explain'. Anthropic Claude reads the stack and gives a plain-English diagnosis plus a fix idea. Opt-in." />
        <Feature icon={<AlertTriangle className="h-6 w-6" />} title="Self-hosted"
          desc="One Go binary + one SQLite file. Run it on a $5 box. No data leaves your infrastructure." />
      </section>

      <footer className="border-t border-slate-800 py-8 text-center text-sm text-slate-500">
        Sentinel · MIT license · Go + Next.js + Anthropic Claude (optional)
      </footer>
    </main>
  );
}

function Feature({ icon, title, desc }: { icon: React.ReactNode; title: string; desc: string }) {
  return (
    <div className="rounded-2xl border border-slate-800 bg-slate-900/50 p-6 backdrop-blur">
      <div className="mb-3 inline-flex h-10 w-10 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
        {icon}
      </div>
      <h3 className="text-lg font-semibold text-white">{title}</h3>
      <p className="mt-2 text-sm text-slate-400">{desc}</p>
    </div>
  );
}
