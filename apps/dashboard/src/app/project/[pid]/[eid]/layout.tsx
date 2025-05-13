import EnvironmentLayoutComponent from './layoutComponent';

export default async function EnvironmentLayout({
  children,
  params,
}: {
  children: React.ReactNode;
  params: Promise<{ pid: string; eid: string }>;
}) {
  const { pid, eid } = await params;
  return <EnvironmentLayoutComponent pid={pid} eid={eid} children={children} />
}
