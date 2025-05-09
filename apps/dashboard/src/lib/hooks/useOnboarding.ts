'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useProjects } from '@/lib/context/projectContext';

export function useOnboardingRedirect({
  shouldRedirect = true,
  onboardingPath = '/onboarding',
  dashboardPath = '/dashboard',
  mode = 'not-onboarded'
}: {
  shouldRedirect?: boolean;
  onboardingPath?: string;
  dashboardPath?: string;
  mode?: 'not-onboarded' | 'onboarded' | 'both';
} = {}) {
  const { isOnboarded, isLoading } = useProjects();
  const router = useRouter();

  useEffect(() => {
    if (!shouldRedirect || isLoading) return;

    if (mode === 'not-onboarded' || mode === 'both') {
      if (!isOnboarded) {
        router.push(onboardingPath);
      }
    }

    if (mode === 'onboarded' || mode === 'both') {
      if (isOnboarded) {
        router.push(dashboardPath);
      }
    }
  }, [isLoading, isOnboarded, shouldRedirect, onboardingPath, dashboardPath, mode, router]);

  return { isOnboarded, isLoading };
}
