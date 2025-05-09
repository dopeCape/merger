'use client';

import { useEffect, ReactNode } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/lib/context/authContext';
import { LoaderCircle } from 'lucide-react';

interface AuthRedirectProps {
  children: ReactNode;
}

export default function AuthRedirect({ children }: AuthRedirectProps) {
  const { isAuthenticated, isLoading } = useAuth();
  const router = useRouter();
  console.log(isAuthenticated, isLoading)

  useEffect(() => {
    if (!isLoading && isAuthenticated) {
      router.push('/dashboard');
    }
  }, [isAuthenticated, isLoading, router]);

  if (isLoading) {
    return <div className="flex items-center justify-center min-h-screen">
      <LoaderCircle className='animate-spin text-primary' />
    </div>;
  }

  if (isAuthenticated) {
    return null;
  }

  return <>{children}</>;
}
