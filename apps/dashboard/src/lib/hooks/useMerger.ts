'use client';

import { useEffect, useState } from 'react';
import Merger, { CookieAuthProvider } from '@merger/sdk';

// Create a singleton instance to prevent recreation on every render
let mergerClient: Merger | null = null;

/**
 * Hook to access the Merger SDK client
 * Uses a singleton pattern to ensure only one instance is created
 * Automatically uses CookieAuthProvider for auth with HTTP-only cookies
 */
export function useMerger() {
  const [client, setClient] = useState<Merger | null>(mergerClient);

  useEffect(() => {
    if (!mergerClient) {
      mergerClient = new Merger({
        url: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080',
        authProvider: new CookieAuthProvider(),
        retry: {
          maxRetries: 3,
        }
      });

      setClient(mergerClient);
    }
  }, []);
  return client;
}

