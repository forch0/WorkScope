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
    </div>
  );
}
