'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useEnvironments } from '@/lib/context/environmentContext';
import { LoaderCircle } from 'lucide-react';

export default function EnvironmentLayoutComponent({
  children,
  pid,
  eid
}: {
  children: React.ReactNode;
  pid: string,
  eid: string
}) {
  const router = useRouter();
  const {
    isLoading,
    getEnvironmentById,
    selectEnvironment
  } = useEnvironments();

  const [isInitialized, setIsInitialized] = useState(false);

  useEffect(() => {
    if (isLoading) return;
    const environment = getEnvironmentById(eid);
    if (!environment) {
      console.error(`Environment with ID ${eid} not found for project ${pid}`);
      router.replace(`/project/${pid}`);
      return;
    }
    selectEnvironment(eid);
    setIsInitialized(true);
  }, [isLoading, pid, eid, getEnvironmentById, selectEnvironment, router]);

  if (isLoading || !isInitialized) {
    return (
      <div className="h-screen grid place-items-center">
        <LoaderCircle size={40} className="text-primary animate-spin mb-4" />
      </div>
    );
  }

  return (
    <div className="">
      {children}
    </div>
  );
}
