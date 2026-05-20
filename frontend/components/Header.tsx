'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { LogOut } from 'lucide-react';
import { clearAuth, getStoredUser } from '@/lib/auth';

export default function Header({ title, children }: { title: string; children?: React.ReactNode }) {
  const router = useRouter();
  const [user, setUser] = useState<any>(null);
  useEffect(() => { setUser(getStoredUser()); }, []);

  function logout() {
    clearAuth();
    router.replace('/login');
  }

  return (
    <header className="flex items-center justify-between border-b border-slate-200 bg-white px-6 py-4 dark:border-slate-800 dark:bg-slate-900">
      <div className="flex items-center gap-3">
        <h1 className="text-xl font-semibold">{title}</h1>
        {children}
      </div>
      <div className="flex items-center gap-3">
        {user && (
          <div className="text-right text-sm">
            <div className="font-medium">{user.name || user.email}</div>
            <div className="text-xs uppercase text-slate-500">{user.role}</div>
          </div>
        )}
        <button onClick={logout} className="btn-secondary" title="Sign out">
          <LogOut className="h-4 w-4" />
        </button>
      </div>
    </header>
  );
}
