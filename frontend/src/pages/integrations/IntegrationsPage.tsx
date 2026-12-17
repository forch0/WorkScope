import { useState } from "react";
import { Button, Card, Input } from "@heroui/react";
import { formatDistanceToNow, parseISO } from "date-fns";
import { Link } from "react-router-dom";
import { toast } from "sonner";
import { Github, PlusCircle, Upload } from "lucide-react";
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

const cols: ColumnDef<DataSource, any>[] = [
  {
    accessorKey: "name",
    header: "Name",
    cell: (c) => (
      <Link
        to={`/integrations/${c.row.original.id}`}
        className="font-medium text-accent hover:underline"
      >
        {c.getValue()}
      </Link>
    ),
  },
  { accessorKey: "provider", header: "Provider" },
  { accessorKey: "status", header: "Status" },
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
      <h1 className="text-2xl font-semibold">Integrations</h1>

      <section aria-label="Connected sources">
        <h2 className="mb-2 text-sm font-medium">Connected sources</h2>
        <DataTable
          data={sources.data?.data}
          columns={cols}
          isLoading={sources.isLoading}
          error={sources.error}
          empty="No sources connected yet"
        />
      </section>

      <section aria-label="Add a CSV source">
        <Card>
          <Card.Header className="p-4 pb-0">
            <Card.Title className="flex items-center gap-2">
              <PlusCircle className="size-4" aria-hidden />
              Add CSV source
            </Card.Title>
            <Card.Description>
              Upload a workforce or ops-requests CSV — a sync is queued
              automatically.
            </Card.Description>
          </Card.Header>
          <Card.Content className="space-y-3 p-4">
            <div className="flex flex-wrap items-end gap-3">
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Source name
                <Input
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="e.g. ops-requests"
                  className="w-56"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Profile
                <select
                  value={profile}
                  onChange={(e) => setProfile(e.target.value)}
                  className="rounded-md border border-default-300 bg-transparent px-2 py-1 text-sm"
                >
                  <option value="operational_requests">Operational requests</option>
                  <option value="workforce_members">Workforce members</option>
                </select>
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                CSV file
                <input
                  type="file"
                  accept=".csv,text/csv"
                  onChange={(e) => setFile(e.target.files?.[0] ?? null)}
                  className="text-sm"
                />
              </label>
              <Button
                onPress={() => void onUploadAndCreate()}
                isDisabled={create.isPending || upload.isPending}
              >
                <Upload className="size-4" aria-hidden />
                {upload.isPending || create.isPending
                  ? "Creating…"
                  : "Upload & connect"}
              </Button>
            </div>
          </Card.Content>
        </Card>
      </section>

      <section aria-label="Connect GitHub">
        <Card>
          <Card.Header className="p-4 pb-0">
            <Card.Title className="flex items-center gap-2">
              <Github className="size-4" aria-hidden />
              Connect GitHub
            </Card.Title>
            <Card.Description>
              Repos and issues sync on an interval. The token is stored
              encrypted and never shown again.
            </Card.Description>
          </Card.Header>
          <Card.Content className="space-y-3 p-4">
            <div className="flex flex-wrap items-end gap-3">
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Source name
                <Input
                  value={gh.name}
                  onChange={(e) => setGh({ ...gh, name: e.target.value })}
                  placeholder="e.g. acme-github"
                  className="w-48"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Owner / org
                <Input
                  value={gh.owner}
                  onChange={(e) => setGh({ ...gh, owner: e.target.value })}
                  placeholder="acme"
                  className="w-40"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Repos (comma-separated)
                <Input
                  value={gh.repos}
                  onChange={(e) => setGh({ ...gh, repos: e.target.value })}
                  placeholder="api, web"
                  className="w-48"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Access token
                <Input
                  type="password"
                  value={gh.token}
                  onChange={(e) => setGh({ ...gh, token: e.target.value })}
                  placeholder="ghp_…"
                  className="w-48"
                  autoComplete="off"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Interval (min)
                <Input
                  type="number"
                  min={1}
                  max={1440}
                  value={String(gh.interval)}
                  onChange={(e) =>
                    setGh({ ...gh, interval: Number(e.target.value) || 15 })
                  }
                  className="w-24"
                />
              </label>
              <Button
                onPress={() => void onCreateGithub()}
                isDisabled={create.isPending}
              >
                Connect
              </Button>
            </div>
          </Card.Content>
        </Card>
      </section>

      <section aria-label="Connect Jira">
        <Card>
          <Card.Header className="p-4 pb-0">
            <Card.Title>Connect Jira</Card.Title>
            <Card.Description>
              Work items + transition history power the Delivery page. Email +
              API token for Jira Cloud; leave email empty for a DC bearer PAT.
            </Card.Description>
          </Card.Header>
          <Card.Content className="space-y-3 p-4">
            <div className="flex flex-wrap items-end gap-3">
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Source name
                <Input value={jira.name}
                  onChange={(e) => setJira({ ...jira, name: e.target.value })}
                  placeholder="e.g. acme-jira" className="w-40" />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Base URL
                <Input value={jira.baseUrl}
                  onChange={(e) => setJira({ ...jira, baseUrl: e.target.value })}
                  placeholder="https://acme.atlassian.net" className="w-56" />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Project keys
                <Input value={jira.projects}
                  onChange={(e) => setJira({ ...jira, projects: e.target.value })}
                  placeholder="PLAT, WEB" className="w-32" />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Email (Cloud)
                <Input value={jira.email}
                  onChange={(e) => setJira({ ...jira, email: e.target.value })}
                  placeholder="bot@acme.com" className="w-44" autoComplete="off" />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                API token
                <Input type="password" value={jira.token}
                  onChange={(e) => setJira({ ...jira, token: e.target.value })}
                  className="w-44" autoComplete="off" />
              </label>
              <Button onPress={() => void onCreateJira()} isDisabled={create.isPending}>
                Connect
              </Button>
            </div>
          </Card.Content>
        </Card>
      </section>

      <section aria-label="Connect GitLab">
        <Card>
          <Card.Header className="p-4 pb-0">
            <Card.Title>Connect GitLab</Card.Title>
            <Card.Description>
              Project ids sync issues + merge requests. Works with gitlab.com
              or a self-hosted base URL.
            </Card.Description>
          </Card.Header>
          <Card.Content className="space-y-3 p-4">
            <div className="flex flex-wrap items-end gap-3">
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Source name
                <Input value={gl.name}
                  onChange={(e) => setGl({ ...gl, name: e.target.value })}
                  placeholder="e.g. acme-gitlab" className="w-40" />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Project ids (comma-separated)
                <Input value={gl.projects}
                  onChange={(e) => setGl({ ...gl, projects: e.target.value })}
                  placeholder="42, 87" className="w-40" />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Base URL (optional)
                <Input value={gl.baseUrl}
                  onChange={(e) => setGl({ ...gl, baseUrl: e.target.value })}
                  placeholder="https://gitlab.example.com" className="w-56" />
              </label>
              <label className="flex flex-col gap-1 text-xs text-default-500">
                Access token
                <Input type="password" value={gl.token}
                  onChange={(e) => setGl({ ...gl, token: e.target.value })}
                  placeholder="glpat-…" className="w-44" autoComplete="off" />
              </label>
              <Button onPress={() => void onCreateGitlab()} isDisabled={create.isPending}>
                Connect
              </Button>
            </div>
          </Card.Content>
        </Card>
      </section>
    </div>
  );
}
