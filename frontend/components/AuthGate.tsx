'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { getToken } from '@/lib/auth';

export default function AuthGate({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const [ready, setReady] = useState(false);
  useEffect(() => {
    if (!getToken()) { router.replace('/login'); return; }
    setReady(true);
  }, [router]);
  if (!ready) return <div className="flex h-screen items-center justify-center text-slate-500">Loading...</div>;
  return <>{children}</>;
}
