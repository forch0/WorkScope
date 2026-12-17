import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, qs } from "../lib/api";
import type {
  AiAnswer,
  AuditLogRow,
  Conversation,
  ConversationMessage,
  DataSource,
  DeliveryOverview,
  DqFinding,
  EngineeringOverview,
  Envelope,
  IdentityCandidate,
  IssueRow,
  IssueTrendBucket,
  MetricDefinition,
  OperationsOverview,
  OpsRequestRow,
  OpsTrendBucket,
  OrgDepartment,
  ProjectDuration,
  ProjectWIP,
  PullRequestRow,
  ResolutionGroup,
  ReviewMetric,
  SyncRun,
  User,
  WorkItemRow,
} from "../lib/types";

// type alias (not interface) so call sites satisfy qs()'s Record signature.
export type RangeFilter = {
  from?: string;
  to?: string;
  granularity?: string;
};

// --- admin users ------------------------------------------------------------

export function useUsers() {
  return useQuery({
    queryKey: ["admin", "users"],
    queryFn: () => api.get<Envelope<User[]>>("/admin/users"),
  });
}

// --- integrations -----------------------------------------------------------

export function useIntegrations() {
  return useQuery({
    queryKey: ["integrations"],
    queryFn: () => api.get<Envelope<DataSource[]>>("/integrations"),
  });
}

export function useIntegration(id: string) {
  return useQuery({
    queryKey: ["integrations", id],
    queryFn: () => api.get<Envelope<DataSource>>(`/integrations/${id}`),
    enabled: !!id,
  });
}

export function useSyncRuns(id: string) {
  return useQuery({
    queryKey: ["integrations", id, "sync-runs"],
    queryFn: () =>
      api.get<Envelope<SyncRun[]>>(`/integrations/${id}/sync-runs`),
    enabled: !!id,
    refetchInterval: 15_000,
  });
}

export function useTriggerSync(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () =>
      api.post<{ status: string }>(`/integrations/${id}/sync`),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["integrations"] });
    },
  });
}

export function useCreateIntegration() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: Record<string, unknown>) =>
      api.post<Envelope<DataSource>>("/integrations", body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["integrations"] }),
  });
}

export function useUploadCsv() {
  return useMutation({
    mutationFn: (file: File) => {
      const form = new FormData();
      form.append("file", file);
      return api.upload<Envelope<{ path: string }>>(
        "/integrations/uploads",
        form,
      );
    },
  });
}

// --- analytics --------------------------------------------------------------

export function useMetricDefinitions() {
  return useQuery({
    queryKey: ["analytics", "metrics"],
    queryFn: () => api.get<Envelope<MetricDefinition[]>>("/analytics/metrics"),
    staleTime: 5 * 60_000,
  });
}

// --- engineering ------------------------------------------------------------

export function useEngOverview(f: RangeFilter) {
  return useQuery({
    queryKey: ["eng", "overview", f],
    queryFn: () =>
      api.get<Envelope<EngineeringOverview>>(
        `/engineering/overview${qs(f)}`,
      ),
  });
}

export function useIssues(
  f: RangeFilter & { state?: string; category?: string; repo?: string; page?: number; page_size?: number },
) {
  return useQuery({
    queryKey: ["eng", "issues", f],
    queryFn: () => api.get<Envelope<IssueRow[]>>(`/engineering/issues${qs(f)}`),
  });
}

export function useIssueTrends(f: RangeFilter) {
  return useQuery({
    queryKey: ["eng", "issue-trends", f],
    queryFn: () =>
      api.get<Envelope<IssueTrendBucket[]>>(
        `/engineering/issue-trends${qs(f)}`,
      ),
  });
}

export function usePullRequests(
  f: RangeFilter & { state?: string; repo?: string; page?: number; page_size?: number },
) {
  return useQuery({
    queryKey: ["eng", "pull-requests", f],
    queryFn: () =>
      api.get<Envelope<PullRequestRow[]>>(
        `/engineering/pull-requests${qs(f)}`,
      ),
  });
}

export function useReviewMetrics(f: RangeFilter) {
  return useQuery({
    queryKey: ["eng", "review-metrics", f],
    queryFn: () =>
      api.get<Envelope<ReviewMetric[]>>(
        `/engineering/review-metrics${qs(f)}`,
      ),
  });
}

// --- operations -------------------------------------------------------------

export function useOpsOverview(f: RangeFilter) {
  return useQuery({
    queryKey: ["ops", "overview", f],
    queryFn: () =>
      api.get<Envelope<OperationsOverview>>(`/operations/overview${qs(f)}`),
  });
}

export function useOpsRequests(
  f: RangeFilter & { status?: string; category?: string; department?: string; page?: number; page_size?: number },
) {
  return useQuery({
    queryKey: ["ops", "requests", f],
    queryFn: () =>
      api.get<Envelope<OpsRequestRow[]>>(`/operations/requests${qs(f)}`),
  });
}

export function useOpsResolutionTimes(f: RangeFilter) {
  return useQuery({
    queryKey: ["ops", "resolution-times", f],
    queryFn: () =>
      api.get<
        Envelope<{ by_category: ResolutionGroup[]; by_department: ResolutionGroup[] }>
      >(`/operations/resolution-times${qs(f)}`),
  });
}

export function useOpsTrends(f: RangeFilter) {
  return useQuery({
    queryKey: ["ops", "trends", f],
    queryFn: () =>
      api.get<Envelope<OpsTrendBucket[]>>(`/operations/trends${qs(f)}`),
  });
}

// --- delivery (§6.2, Jira work items) -----------------------------------------

export function useDeliveryOverview(f: RangeFilter) {
  return useQuery({
    queryKey: ["delivery", "overview", f],
    queryFn: () =>
      api.get<Envelope<DeliveryOverview>>(`/delivery/overview${qs(f)}`),
  });
}

export function useDeliveryWorkItems(
  f: RangeFilter & {
    status?: string;
    project?: string;
    item_type?: string;
    blocked?: boolean;
    page?: number;
    page_size?: number;
  },
) {
  return useQuery({
    queryKey: ["delivery", "work-items", f],
    queryFn: () =>
      api.get<Envelope<WorkItemRow[]>>(
        `/delivery/work-items${qs({
          ...f,
          blocked: f.blocked ? "true" : undefined,
        })}`,
      ),
  });
}

export function useDeliveryCycleTime(f: RangeFilter) {
  return useQuery({
    queryKey: ["delivery", "cycle-time", f],
    queryFn: () =>
      api.get<Envelope<ProjectDuration[]>>(`/delivery/cycle-time${qs(f)}`),
  });
}

export function useDeliveryLeadTime(f: RangeFilter) {
  return useQuery({
    queryKey: ["delivery", "lead-time", f],
    queryFn: () =>
      api.get<Envelope<ProjectDuration[]>>(`/delivery/lead-time${qs(f)}`),
  });
}

export function useDeliveryWIP(f: RangeFilter) {
  return useQuery({
    queryKey: ["delivery", "wip", f],
    queryFn: () =>
      api.get<Envelope<ProjectWIP[]>>(`/delivery/work-in-progress${qs(f)}`),
  });
}

// --- admin: data quality + identities ---------------------------------------

export function useDataQuality(params: {
  issue_type?: string;
  unresolved?: boolean;
  page?: number;
  page_size?: number;
}) {
  return useQuery({
    queryKey: ["admin", "data-quality", params],
    queryFn: () =>
      api.get<Envelope<DqFinding[]>>(
        `/admin/data-quality${qs({ ...params, unresolved: params.unresolved ? "true" : undefined })}`,
      ),
  });
}

export function useResolveDq() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: number) =>
      api.post(`/admin/data-quality/${id}/resolve`),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["admin", "data-quality"] }),
  });
}

export function useIdentityCandidates(status?: string) {
  return useQuery({
    queryKey: ["admin", "identity-candidates", status],
    queryFn: () =>
      api.get<Envelope<IdentityCandidate[]>>(
        `/admin/identity-candidates${qs({ status })}`,
      ),
  });
}

export function useAuditLogs(params: {
  action?: string;
  actor?: string;
  page?: number;
  page_size?: number;
}) {
  return useQuery({
    queryKey: ["admin", "audit-logs", params],
    queryFn: () =>
      api.get<Envelope<AuditLogRow[]>>(
        `/admin/audit-logs${qs(params)}`,
      ),
  });
}

export function useOrganisation() {
  return useQuery({
    queryKey: ["admin", "organisation"],
    queryFn: () =>
      api.get<Envelope<OrgDepartment[]>>("/admin/organisation"),
  });
}

// --- Intelligence (§7) -------------------------------------------------------

export function useConversations() {
  return useQuery({
    queryKey: ["intelligence", "conversations"],
    queryFn: () =>
      api.get<Envelope<Conversation[]>>("/intelligence/conversations"),
  });
}

export function useConversation(id: string | undefined) {
  return useQuery({
    queryKey: ["intelligence", "conversations", id],
    enabled: !!id,
    queryFn: () =>
      api.get<Envelope<{ conversation: Conversation; messages: ConversationMessage[] }>>(
        `/intelligence/conversations/${id}`,
      ),
  });
}

export function useAskQuestion() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: { question: string; conversation_id?: string }) =>
      api.post<Envelope<AiAnswer>>("/intelligence/query", body).then((e) => e.data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["intelligence", "conversations"] });
    },
  });
}

export function useResolveIdentity() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: { id: string; action: "approve" | "reject"; member_id?: string }) =>
      api.post(`/admin/identity-candidates/${body.id}`, {
        action: body.action,
        member_id: body.member_id,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "identity-candidates"] });
      qc.invalidateQueries({ queryKey: ["admin", "data-quality"] });
    },
  });
}
