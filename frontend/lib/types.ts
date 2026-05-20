export type User = {
  id: string;
  email: string;
  name: string;
  role: 'admin' | 'member';
  created_at: string;
};

export type Platform = 'javascript' | 'node' | 'python' | 'go' | 'other';

export type Project = {
  id: string;
  user_id: string;
  name: string;
  slug: string;
  platform: Platform;
  public_key: string;
  notification_channel_ids: string[];
  created_at: string;
  events_last_24h?: number;
  open_issues?: number;
};

export type Level = 'error' | 'warning' | 'info' | 'fatal' | 'debug';
export type IssueStatus = 'unresolved' | 'resolved' | 'ignored';

export type StackFrame = {
  function: string;
  filename: string;
  lineno: number;
  colno: number;
  in_app: boolean;
  context_line?: string;
};

export type Breadcrumb = {
  timestamp: string;
  type: string;
  category: string;
  message?: string;
  data?: Record<string, any>;
  level?: string;
};

export type EventException = { type: string; value: string };
export type EventUser = { id?: string; email?: string; username?: string; ip?: string };

export type Event = {
  id: string;
  project_id: string;
  issue_id: string;
  fingerprint: string;
  platform: string;
  release?: string;
  environment?: string;
  level: Level;
  message?: string;
  exception: EventException;
  stacktrace?: StackFrame[];
  breadcrumbs?: Breadcrumb[];
  tags?: Record<string, string>;
  extra?: Record<string, any>;
  user?: EventUser;
  received_at: string;
  occurred_at: string;
};

export type Issue = {
  id: string;
  project_id: string;
  project_name?: string;
  fingerprint: string;
  title: string;
  culprit: string;
  level: Level;
  platform: string;
  status: IssueStatus;
  event_count: number;
  user_count: number;
  first_seen: string;
  last_seen: string;
  ai_explanation?: string;
  ai_suggestion?: string;
  ai_generated_at?: string | null;
};

export type ChannelType = 'email' | 'slack' | 'telegram' | 'webhook';

export type NotificationChannel = {
  id: string;
  user_id: string;
  name: string;
  type: ChannelType;
  config: Record<string, any>;
  is_active: boolean;
  created_at: string;
};

export type DashboardStats = {
  total_projects: number;
  open_issues: number;
  resolved_issues: number;
  ignored_issues: number;
  events_last_24h: number;
  events_last_7_days: number;
  unique_errors_24h: number;
};

export type TimelinePoint = { day: string; total: number; errors: number };

export type AIExplanation = {
  summary: string;
  diagnosis: string;
  suggestion: string;
  generated_at: string | null;
  cached: boolean;
};
