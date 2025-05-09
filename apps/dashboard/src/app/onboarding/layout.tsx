'use client';

import { useProjects } from '@/lib/context/projectContext';
import { useRouter } from 'next/navigation';
import { useEffect, useState } from 'react';
import { LoaderCircle } from 'lucide-react';
import * as motion from "motion/react-client";

export default function OnboardingLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const { isOnboarded, isLoading } = useProjects();
  const router = useRouter();
  const [shouldRender, setShouldRender] = useState(false);

  useEffect(() => {
    if (isLoading) return;

    if (isOnboarded) {
      router.replace('/dashboard');
      return;
    }

    setShouldRender(true);
  }, [isLoading, isOnboarded, router]);

  if (!shouldRender) {
    return (
      <div className="w-screen h-screen grid place-items-center">
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          className="flex flex-col items-center"
        >
          <LoaderCircle size={40} className="text-primary animate-spin mb-4" />
        </motion.div>
      </div>
    );
  }
  return children;
}
