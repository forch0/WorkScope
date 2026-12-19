import { useState } from "react";
import { formatDistanceToNow, parseISO } from "date-fns";
import { Link } from "react-router-dom";
import { toast } from "sonner";
import { Github, PlusCircle, Upload } from "lucide-react";
import { Button, Card, CardBody, CardHeader, Input, PageHeader, StatusPill, statusTone } from "../../components/ui";
import { DataTable } from "../../components/DataTable";
import { ApiError } from "../../lib/api";
import {
  useCreateIntegration,
  useIntegrations,
  useUploadCsv,
} from "../../hooks/queries";
import type { DataSource } from "../../lib/types";
import type { ColumnDef } from "@tanstack/react-table";

function fmt(iso: string | null) {
  return iso
    ? formatDistanceToNow(parseISO(iso), { addSuffix: true })
    : "never";
}

const LABEL = "flex flex-col gap-1 text-xs text-fg-3";
const SELECT =
  "rounded-md border border-line bg-surface-2 px-2 py-2 text-sm text-fg transition-colors hover:border-line-strong focus:border-line-strong focus:outline-none";

const cols: ColumnDef<DataSource, any>[] = [
  {
    accessorKey: "name",
    header: "Name",
    cell: (c) => (
      <Link
        to={`/app/integrations/${c.row.original.id}`}
        className="font-medium text-accent hover:underline"
      >
        {c.getValue()}
      </Link>
    ),
  },
  { accessorKey: "provider", header: "Provider", cell: (c) => <span className="font-mono text-xs">{String(c.getValue())}</span> },
  {
    accessorKey: "status",
    header: "Status",
    cell: (c) => <StatusPill tone={statusTone(String(c.getValue()))} label={String(c.getValue())} />,
  },
  {
    accessorKey: "last_synced_at",
    header: "Last synced",
    cell: (c) => fmt(c.getValue()),
  },
];

export function IntegrationsPage() {
  const sources = useIntegrations();
  const create = useCreateIntegration();
  const upload = useUploadCsv();
  const [file, setFile] = useState<File | null>(null);
  const [profile, setProfile] = useState("operational_requests");
  const [name, setName] = useState("");
  const [gh, setGh] = useState({ name: "", owner: "", repos: "", token: "", interval: 15 });
  const [jira, setJira] = useState({ name: "", baseUrl: "", projects: "", email: "", token: "" });
  const [gl, setGl] = useState({ name: "", baseUrl: "", projects: "", token: "" });

  const onUploadAndCreate = async () => {
    if (!file || !name.trim()) {
      toast.error("Pick a CSV file and name the source");
      return;
    }
    try {
      const res = await upload.mutateAsync(file);
      const path = res.data.path;
      await create.mutateAsync({
        provider: "csv",
        name: name.trim(),
        configuration: { path, profile },
      });
      toast.success("Source created — sync queued");
      setFile(null);
      setName("");
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : "Upload failed");
    }
  };

  const onCreateGithub = async () => {
    const repos = gh.repos
      .split(/[,\s]+/)
      .map((s) => s.trim())
      .filter(Boolean);
    if (!gh.name.trim() || !gh.owner.trim() || !repos.length || !gh.token.trim()) {
      toast.error("Name, owner, repos and token are all required");
      return;
    }
    try {
      await create.mutateAsync({
        provider: "github",
        name: gh.name.trim(),
        configuration: { owner: gh.owner.trim(), repos },
        credentials: { token: gh.token.trim() },
        sync_interval_minutes: gh.interval,
      });
      toast.success("GitHub source created — sync queued");
      setGh({ name: "", owner: "", repos: "", token: "", interval: 15 });
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : "Create failed");
    }
  };

  const onCreateJira = async () => {
    const projects = jira.projects
      .split(/[,\s]+/)
      .map((s) => s.trim().toUpperCase())
      .filter(Boolean);
    if (!jira.name.trim() || !jira.baseUrl.trim() || !projects.length || !jira.token.trim()) {
      toast.error("Name, base URL, project keys and token are required");
      return;
    }
    try {
      await create.mutateAsync({
        provider: "jira",
        name: jira.name.trim(),
        configuration: { base_url: jira.baseUrl.trim(), projects },
        credentials: { email: jira.email.trim(), token: jira.token.trim() },
      });
      toast.success("Jira source created — sync queued");
      setJira({ name: "", baseUrl: "", projects: "", email: "", token: "" });
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : "Create failed");
    }
  };

  const onCreateGitlab = async () => {
    const projects = gl.projects
      .split(/[,\s]+/)
      .map((s) => Number(s.trim()))
      .filter((n) => Number.isInteger(n) && n > 0);
    if (!gl.name.trim() || !projects.length || !gl.token.trim()) {
      toast.error("Name, numeric project ids and token are required");
      return;
    }
    try {
      await create.mutateAsync({
        provider: "gitlab",
        name: gl.name.trim(),
        configuration: {
          projects,
          ...(gl.baseUrl.trim() ? { base_url: gl.baseUrl.trim() } : {}),
        },
        credentials: { token: gl.token.trim() },
      });
      toast.success("GitLab source created — sync queued");
      setGl({ name: "", baseUrl: "", projects: "", token: "" });
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : "Create failed");
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Integrations"
        description="Source systems feeding the canonical model — credentials are stored encrypted"
      />

      <Card>
        <CardHeader title="Connected sources" />
        <CardBody>
          <DataTable
            data={sources.data?.data}
            columns={cols}
            isLoading={sources.isLoading}
            error={sources.error}
            emptyTitle="No sources connected yet"
          />
        </CardBody>
      </Card>

      <Card>
        <CardHeader
          title={
            <span className="flex items-center gap-2">
              <PlusCircle className="size-4 text-people" aria-hidden />
              Add CSV source
            </span>
          }
          description="Upload a workforce or ops-requests CSV — a sync is queued automatically."
        />
        <CardBody>
          <div className="flex flex-wrap items-end gap-3">
            <label className={LABEL}>
              Source name
              <Input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="e.g. ops-requests"
                className="w-56"
              />
            </label>
            <label className={LABEL}>
              Profile
              <select value={profile} onChange={(e) => setProfile(e.target.value)} className={SELECT}>
                <option value="operational_requests">Operational requests</option>
                <option value="members">Workforce members</option>
              </select>
            </label>
            <label className={LABEL}>
              CSV file
              <input
                type="file"
                accept=".csv,text/csv"
                onChange={(e) => setFile(e.target.files?.[0] ?? null)}
                className="text-sm text-fg-2"
              />
            </label>
            <Button
              onClick={() => void onUploadAndCreate()}
              disabled={create.isPending || upload.isPending}
            >
              <Upload className="size-4" aria-hidden />
              {upload.isPending || create.isPending ? "Creating…" : "Upload & connect"}
            </Button>
          </div>
        </CardBody>
      </Card>

      <div className="grid gap-4 xl:grid-cols-3">
        <Card>
          <CardHeader
            title={
              <span className="flex items-center gap-2">
                <Github className="size-4 text-systems" aria-hidden />
                GitHub
              </span>
            }
            description="Repos + issues on an interval. Token stored encrypted."
          />
          <CardBody className="space-y-3">
            <label className={LABEL}>
              Source name
              <Input value={gh.name} onChange={(e) => setGh({ ...gh, name: e.target.value })} placeholder="acme-github" />
            </label>
            <label className={LABEL}>
              Owner / org
              <Input value={gh.owner} onChange={(e) => setGh({ ...gh, owner: e.target.value })} placeholder="acme" />
            </label>
            <label className={LABEL}>
              Repos (comma-separated)
              <Input value={gh.repos} onChange={(e) => setGh({ ...gh, repos: e.target.value })} placeholder="api, web" />
            </label>
            <label className={LABEL}>
              Access token
              <Input type="password" value={gh.token} onChange={(e) => setGh({ ...gh, token: e.target.value })} placeholder="ghp_…" autoComplete="off" />
            </label>
            <label className={LABEL}>
              Interval (min)
              <Input type="number" min={1} max={1440} value={String(gh.interval)}
                onChange={(e) => setGh({ ...gh, interval: Number(e.target.value) || 15 })} className="w-24" />
            </label>
            <Button onClick={() => void onCreateGithub()} disabled={create.isPending} className="w-full">
              Connect GitHub
            </Button>
          </CardBody>
        </Card>

        <Card>
          <CardHeader
            title={
              <span className="flex items-center gap-2">
                <PlusCircle className="size-4 text-insight" aria-hidden />
                Jira
              </span>
            }
            description="Work items + transitions power the Delivery page. Email for Cloud; empty for a DC bearer PAT."
          />
          <CardBody className="space-y-3">
            <label className={LABEL}>
              Source name
              <Input value={jira.name} onChange={(e) => setJira({ ...jira, name: e.target.value })} placeholder="acme-jira" />
            </label>
            <label className={LABEL}>
              Base URL
              <Input value={jira.baseUrl} onChange={(e) => setJira({ ...jira, baseUrl: e.target.value })} placeholder="https://acme.atlassian.net" />
            </label>
            <label className={LABEL}>
              Project keys
              <Input value={jira.projects} onChange={(e) => setJira({ ...jira, projects: e.target.value })} placeholder="PLAT, WEB" />
            </label>
            <label className={LABEL}>
              Email (Cloud)
              <Input value={jira.email} onChange={(e) => setJira({ ...jira, email: e.target.value })} placeholder="bot@acme.com" autoComplete="off" />
            </label>
            <label className={LABEL}>
              API token
              <Input type="password" value={jira.token} onChange={(e) => setJira({ ...jira, token: e.target.value })} autoComplete="off" />
            </label>
            <Button onClick={() => void onCreateJira()} disabled={create.isPending} className="w-full">
              Connect Jira
            </Button>
          </CardBody>
        </Card>

        <Card>
          <CardHeader
            title={
              <span className="flex items-center gap-2">
                <PlusCircle className="size-4 text-people" aria-hidden />
                GitLab
              </span>
            }
            description="Project ids sync issues + merge requests. gitlab.com or self-hosted."
          />
          <CardBody className="space-y-3">
            <label className={LABEL}>
              Source name
              <Input value={gl.name} onChange={(e) => setGl({ ...gl, name: e.target.value })} placeholder="acme-gitlab" />
            </label>
            <label className={LABEL}>
              Project ids (comma-separated)
              <Input value={gl.projects} onChange={(e) => setGl({ ...gl, projects: e.target.value })} placeholder="42, 87" />
            </label>
            <label className={LABEL}>
              Base URL (optional)
              <Input value={gl.baseUrl} onChange={(e) => setGl({ ...gl, baseUrl: e.target.value })} placeholder="https://gitlab.example.com" />
            </label>
            <label className={LABEL}>
              Access token
              <Input type="password" value={gl.token} onChange={(e) => setGl({ ...gl, token: e.target.value })} placeholder="glpat-…" autoComplete="off" />
            </label>
            <Button onClick={() => void onCreateGitlab()} disabled={create.isPending} className="w-full">
              Connect GitLab
            </Button>
          </CardBody>
        </Card>
      </div>
    </div>
  );
}
