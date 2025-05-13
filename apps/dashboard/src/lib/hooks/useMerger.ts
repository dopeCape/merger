'use client';

import { useEffect, useState } from 'react';
import Merger, { CookieAuthProvider } from '@merger/sdk';

let mergerClient: Merger | null = null;
let isInitializing = false;

/**
 * Hook to access the Merger SDK client
 * Uses a singleton pattern to ensure only one instance is created
 * Automatically uses CookieAuthProvider for auth with HTTP-only cookies
 */
export function useMerger() {
  const [client, setClient] = useState<Merger | null>(mergerClient);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    if (mergerClient || isInitializing) {
      return;
    }
    isInitializing = true;
    try {
      const apiUrl = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
      if (!apiUrl.startsWith('http')) {
        throw new Error('Invalid API URL format');
      }
      mergerClient = new Merger({
        url: apiUrl,
        authProvider: new CookieAuthProvider(),
        retry: {
          maxRetries: 3,
        }
      });
      setClient(mergerClient);
    } catch (err) {
      isInitializing = false;
      const errorMessage = err instanceof Error ? err : new Error('Failed to initialize Merger client');
      setError(errorMessage);
      console.error('Merger client initialization failed:', errorMessage);
    }

    return () => {
      if (!mergerClient) {
        isInitializing = false;
      }
    };
  }, []);

  return { client, error };
}
