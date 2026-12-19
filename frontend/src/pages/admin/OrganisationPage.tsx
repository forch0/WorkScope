import { Card, CardBody, CardHeader, PageHeader } from "../../components/ui";
import { ErrorState, LoadingState } from "../../components/states";
import { useOrganisation } from "../../hooks/queries";

export function AdminOrganisationPage() {
  const org = useOrganisation();

  if (org.isLoading) return <LoadingState />;
  if (org.error) return <ErrorState error={org.error} />;

  const depts = org.data?.data ?? [];
  const totalMembers = depts.reduce((n, d) => n + d.member_count, 0);

  return (
    <div className="space-y-6">
      <PageHeader
        title="Organisation"
        description={`${depts.length} departments · ${totalMembers} members`}
      />
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {depts.map((d) => (
          <Card key={d.id}>
            <CardHeader title={d.name} description={`${d.member_count} members`} />
            <CardBody className="pt-2">
              {d.teams.length === 0 ? (
                <p className="text-sm text-fg-3">No teams</p>
              ) : (
                <ul className="space-y-1 text-sm">
                  {d.teams.map((t) => (
                    <li key={t.id} className="text-fg-2">
                      {t.name}
                    </li>
                  ))}
                </ul>
              )}
            </CardBody>
          </Card>
        ))}
      </div>
    </div>
  );
}
