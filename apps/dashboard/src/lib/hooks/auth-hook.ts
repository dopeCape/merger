'use client';

import { useAuth } from '@/lib/context/authContext';
import { useEffect } from 'react';
import { useRouter, usePathname } from 'next/navigation';

export function useProtectedRoute() {
  const { isAuthenticated, isLoading } = useAuth();
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    if (!isLoading && !isAuthenticated) {
      if (pathname !== '/login' && pathname !== '/signup') {
        localStorage.setItem('redirectAfterLogin', pathname);
      }
      router.push('/login');
    }
  }, [isAuthenticated, isLoading, router, pathname]);

  return { isLoading };
}

export function useAuthRedirect() {
  const { isAuthenticated, isLoading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!isLoading && isAuthenticated) {
      const redirectPath = localStorage.getItem('redirectAfterLogin') || '/dashboard';
      localStorage.removeItem('redirectAfterLogin');
      router.push(redirectPath);
    }
  }, [isAuthenticated, isLoading, router]);

  return { isLoading };
}

export function useUser() {
  const { user, isLoading, isAuthenticated } = useAuth();

  return {
    user,
    isLoading,
    isAuthenticated
  };
}

export function useLogin() {
  const { login, isLoading } = useAuth();

  return {
    login,
    isLoading
  };
}

export function useSignup() {
  const { signup, isLoading } = useAuth();

  return {
    signup,
    isLoading
  };
}

export function useLogout() {
  const { logout } = useAuth();
  return { logout };
}
