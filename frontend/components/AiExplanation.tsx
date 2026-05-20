'use client';

import { useState } from 'react';
import ReactMarkdown from 'react-markdown';
import { RefreshCw, Sparkles } from 'lucide-react';
import { api, ApiError } from '@/lib/api';
import type { AIExplanation } from '@/lib/types';
import { timeAgo } from '@/lib/format';

export default function AiExplanationPanel({ issueId }: { issueId: string }) {
  const [data, setData] = useState<AIExplanation | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [disabled, setDisabled] = useState(false);

  async function fetchExplanation(force = false) {
    setLoading(true);
    setError(null);
    try {
      const res = await api.post<AIExplanation>(
        `/api/issues/${issueId}/explain${force ? '?force=true' : ''}`
      );
      setData(res);
    } catch (err: any) {
      if (err instanceof ApiError && err.status === 503) {
        setDisabled(true);
      }
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  if (disabled) {
    return (
      <div className="card p-4">
        <div className="flex items-center gap-2 text-sm font-semibold">
          <Sparkles className="h-4 w-4 text-slate-400" /> AI explanation
        </div>
        <p className="mt-2 text-xs text-slate-500">
          AI is not configured on this server. Set <code className="rounded bg-slate-100 px-1 dark:bg-slate-800">ANTHROPIC_API_KEY</code> in the backend <code className="rounded bg-slate-100 px-1 dark:bg-slate-800">.env</code> to enable it.
        </p>
      </div>
    );
  }

  if (!data && !loading) {
    return (
      <div className="card p-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2 text-sm font-semibold">
            <Sparkles className="h-4 w-4 text-brand-500" /> AI explanation
          </div>
          <button onClick={() => fetchExplanation(false)} className="btn-primary text-xs">
            Explain this error
          </button>
        </div>
        <p className="mt-2 text-xs text-slate-500">
          Ask Claude to read the stack trace and suggest what's wrong. Cached after the first call.
        </p>
        {error && <p className="mt-2 text-xs text-red-500">{error}</p>}
      </div>
    );
  }

  return (
    <div className="card p-4">
      <div className="mb-2 flex items-center justify-between">
        <div className="flex items-center gap-2 text-sm font-semibold">
          <Sparkles className="h-4 w-4 text-brand-500" /> AI explanation
          {data?.cached && <span className="text-[10px] uppercase text-slate-500">cached</span>}
        </div>
        <button onClick={() => fetchExplanation(true)} disabled={loading}
          className="btn-ghost text-xs" title="Regenerate">
          <RefreshCw className={loading ? 'h-3 w-3 animate-spin' : 'h-3 w-3'} />
        </button>
      </div>

      {loading && <p className="text-xs text-slate-500">Thinking — usually takes 3-8 seconds.</p>}

      {data && (
        <div className="space-y-3 text-sm">
          {data.summary && (
            <p className="rounded-lg bg-brand-50 px-3 py-2 text-sm font-medium text-brand-900 dark:bg-brand-900/30 dark:text-brand-200">
              {data.summary}
            </p>
          )}
          {data.diagnosis && (
            <div>
              <div className="mb-1 text-xs font-semibold uppercase text-slate-500">Diagnosis</div>
              <div className="prose prose-sm max-w-none dark:prose-invert">
                <ReactMarkdown>{data.diagnosis}</ReactMarkdown>
              </div>
            </div>
          )}
          {data.suggestion && (
            <div>
              <div className="mb-1 text-xs font-semibold uppercase text-slate-500">Suggested fix</div>
              <div className="prose prose-sm max-w-none dark:prose-invert">
                <ReactMarkdown>{data.suggestion}</ReactMarkdown>
              </div>
            </div>
          )}
          {data.generated_at && (
            <p className="text-[10px] text-slate-500">Generated {timeAgo(data.generated_at)}</p>
          )}
        </div>
      )}
    </div>
  );
}
