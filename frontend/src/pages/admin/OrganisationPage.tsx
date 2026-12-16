import { Card } from "@heroui/react";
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
      <header>
        <h1 className="text-2xl font-semibold">Organisation</h1>
        <p className="text-sm text-default-500">
          {depts.length} departments · {totalMembers} members
        </p>
      </header>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {depts.map((d) => (
          <Card key={d.id}>
            <Card.Header className="p-4 pb-0">
              <Card.Title>{d.name}</Card.Title>
              <Card.Description>{d.member_count} members</Card.Description>
            </Card.Header>
            <Card.Content className="p-4 pt-2">
              {d.teams.length === 0 ? (
                <p className="text-sm text-default-500">No teams</p>
              ) : (
                <ul className="space-y-1 text-sm">
                  {d.teams.map((t) => (
                    <li key={t.id} className="text-default-600">
                      {t.name}
                    </li>
                  ))}
                </ul>
              )}
            </Card.Content>
          </Card>
        ))}
      </div>
    </div>
  );
}
