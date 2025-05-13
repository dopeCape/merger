"use client"
import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useProjects } from '@/lib/context/projectContext';
import { LoaderCircle } from 'lucide-react';

export function ProjectLayoutChild({ pid, children }: { pid: string, children: React.ReactNode }) {
  const router = useRouter();
  const {
    isLoading,
    getProjectById,
    selectProject,
    refreshProjects
  } = useProjects();
  const [isInitialized, setIsInitialized] = useState(false);

  useEffect(() => {
    if (isLoading) return;

    const project = getProjectById(pid);
    if (!project) {
      console.error(`Project with ID ${pid} not found`);
      router.replace('/');
      return;
    }

    selectProject(pid);
    setIsInitialized(true);
  }, [isLoading, pid, getProjectById, selectProject, router]);

  if (isLoading || !isInitialized) {
    return (
      <div className="h-full grid place-items-center">
        <LoaderCircle size={40} className="text-primary animate-spin mb-4" />
      </div>
    );
  }

  return (
    <div>
      {children}
    </div>
  );
}
