import { EmployeePage } from "../../../../../features/people/EmployeePage";

export default async function PeopleEmployeeRoute({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <EmployeePage id={id} />;
}
