import { ProjectLayoutChild } from "./layoutComponent";

export default async function ProjectLayout({
  children,
  params,
}: {
  children: React.ReactNode;
  params: Promise<{ pid: string }>;
}) {
  const id = (await params).pid
  return <ProjectLayoutChild pid={id} children={children} />
}
