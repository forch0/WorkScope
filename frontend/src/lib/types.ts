// API types matching docs/api/openapi.yaml + observed envelopes.

export type Role =
  | "administrator"
  | "executive"
  | "department_manager"
  | "operations_analyst"
  | "engineering_analyst"
  | "viewer";

export interface User {
  id: string;
  organisation_id: string;
  email: string;
  display_name: string;
  status: "active" | "invited" | "disabled";
  roles: Role[];
}

export interface LoginResponse {
  token: string;
  expires_at: string;
  user: User;
}

export interface ErrorEnvelope {
  error: { code: string; message: string; details?: unknown };
}

export interface Meta {
  range?: { from: string; to: string };
  granularity?: string;
  generated_at?: string;
  metric_keys?: string[];
  freshness?: { last_synced_at: string | null } | null;
  page?: PageMeta;
}

export interface PageMeta {
  page: number;
  page_size: number;
  total: number;
}

export interface Envelope<T> {
  data: T;
  meta?: Meta;
}

export interface DataSource {
  id: string;
  organisation_id: string;
  provider: "github" | "csv" | "jira" | "gitlab" | "google_calendar";
  name: string;
  status: "active" | "disabled" | "error";
  configuration: Record<string, unknown>;
  sync_interval_minutes: number;
  last_synced_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface SyncRun {
  id: number;
  data_source_id: string;
  status:
    | "SCHEDULED" | "RUNNING" | "FETCHING" | "VALIDATING" | "NORMALISING"
    | "PERSISTING" | "COMPLETED" | "FAILED" | "RETRYING" | "CANCELLED"
    | "PARTIALLY_COMPLETED";
  started_at: string;
  completed_at: string | null;
  records_processed: number;
  records_failed: number;
  cursor_before: string | null;
  cursor_after: string | null;
  error_summary: string | null;
}

export interface MetricDefinition {
  key: string;
  domain: "engineering" | "operations" | "delivery";
  name: string;
  unit: "count" | "hours" | "days" | "ratio";
  definition: string;
  filters: Record<string, unknown>;
  version: number;
}

export interface EngineeringOverview {
  current: {
    issues_opened: number;
    issues_closed: number;
    issues_open: number;
    avg_resolution_days: number | null;
    median_resolution_days: number | null;
    prs_opened: number;
    prs_merged: number;
    prs_open: number;
    avg_merge_days: number | null;
    repositories: number;
  };
  issue_states: Record<string, number>;
  open_issues_age: Record<string, number>;
  pull_request_states: Record<string, number>;
}

export interface IssueRow {
  external_id: string;
  title: string;
  state: string;
  category: string | null;
  repository: string;
  created_at: string | null;
  closed_at: string | null;
}

export interface PullRequestRow {
  external_id: string;
  state: string;
  repository: string;
  created_at: string | null;
  merged_at: string | null;
  closed_at: string | null;
}

export interface IssueTrendBucket {
  bucket: string;
  opened: number;
  closed: number;
}

export interface ReviewMetric {
  repository: string;
  prs_merged: number;
  prs_closed_unmerged: number;
  avg_merge_days: number | null;
  median_merge_days: number | null;
}

export interface OperationsOverview {
  totals: {
    created_in_range: number;
    resolved_in_range: number;
    open_now: number;
    reopened: number;
    reopened_rate: number | null;
    avg_resolution_hours: number | null;
    median_resolution_hours: number | null;
  };
  by_category: Record<string, number>;
  by_department: Record<string, number>;
}

export interface OpsRequestRow {
  external_id: string;
  category: string;
  status: string;
  priority: string | null;
  department: string | null;
  created_at: string | null;
  resolved_at: string | null;
}

export interface ResolutionGroup {
  group: string;
  resolved: number;
  avg_hours: number | null;
  median_hours: number | null;
  p90_hours: number | null;
}

export interface OpsTrendBucket {
  bucket: string;
  created: number;
  resolved: number;
  backlog: number;
}

// --- delivery (§6.2) ----------------------------------------------------------

export interface DeliveryOverview {
  open_work_items: number;
  work_in_progress: number;
  blocked_items: number;
  total_items: number;
  completed_in_period: number;
  avg_cycle_time_days: number | null;
  avg_lead_time_days: number | null;
}

export interface WorkItemRow {
  id: string;
  project: string;
  external_id: string;
  title: string;
  status: string;
  bucket: "open" | "in_progress" | "blocked" | "done";
  priority: string | null;
  item_type: string | null;
  blocked: boolean;
  created_at: string | null;
  started_at: string | null;
  completed_at: string | null;
}

export interface ProjectDuration {
  project: string;
  count: number;
  avg_days: number | null;
  p50_days: number | null;
  p95_days: number | null;
}

export interface ProjectWIP {
  project: string;
  wip: number;
  blocked: number;
  oldest_days: number | null;
}

export interface DqFinding {
  id: number;
  data_source_id: string | null;
  source_name: string | null;
  entity_type: string | null;
  external_id: string | null;
  issue_type: string;
  detail: string;
  detected_at: string;
  resolved_at: string | null;
}

export interface IdentityCandidate {
  id: string;
  member_id: string | null;
  member_name: string | null;
  provider: string;
  external_id: string;
  confidence: number;
  status: "unmapped" | "suggested" | "verified" | "rejected";
  created_at: string;
}

export interface AuditLogRow {
  id: number;
  actor_email: string | null;
  action: string;
  resource_type: string | null;
  resource_id: string | null;
  metadata: Record<string, unknown> | null;
  created_at: string;
}

export interface OrgDepartment {
  id: string;
  name: string;
  teams: { id: string; name: string }[];
  member_count: number;
}

// --- Intelligence (§7) -------------------------------------------------------

export interface AiFigure {
  label: string;
  value: unknown;
  unit?: string;
}

export interface AiEvidence {
  tool: string;
  metric_keys: string[];
  reporting_period: { from: string; to: string };
  source: string;
  dashboard_link?: string;
}

export interface AiAnswer {
  conversation_id: string;
  answer: string;
  figures: AiFigure[];
  evidence: AiEvidence[];
  interpretation?: string;
  dashboard_links: string[];
  refused: boolean;
  refusal_reason?: string;
}

export interface Conversation {
  id: string;
  title: string;
  created_at: string;
  updated_at: string;
}

export interface ConversationMessage {
  id: number;
  role: "user" | "assistant";
  content: { text?: string } | AiAnswer;
  created_at: string;
}
