'use client';

import React, { createContext, useContext, useState, useEffect, ReactNode } from 'react';
import { useRouter } from 'next/navigation';
import Merger, { CookieAuthProvider, Environment } from '@merger/sdk';
import { useProjects } from './projectContext';

interface EnvironmentsContextType {
  environments: Environment[];
  isLoading: boolean;
  error: Error | null;

  selectedEnvironment: Environment | null;

  selectEnvironment: (environmentId: string) => void;
  navigateToEnvironment: (projectId: string, environmentId: string) => void;
  refreshEnvironments: (projectId?: string) => Promise<void>;

  getEnvironmentById: (environmentId: string) => Environment | null;
  getDefaultEnvironment: () => Environment | null;
}

const EnvironmentsContext = createContext<EnvironmentsContextType | undefined>(undefined);

interface EnvironmentsProviderProps {
  children: ReactNode;
  projectId?: string;
}

const apiUrl = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
if (!apiUrl.startsWith('http')) {
  throw new Error('Invalid API URL format');
}
const client = new Merger({
  url: apiUrl,
  authProvider: new CookieAuthProvider(),
  retry: {
    maxRetries: 3,
  }
});


export function EnvironmentsProvider({ children, projectId }: EnvironmentsProviderProps) {
  const router = useRouter();
  const { selectedProject } = useProjects();

  const [environments, setEnvironments] = useState<Environment[]>([]);
  const [selectedEnvironment, setSelectedEnvironment] = useState<Environment | null>(null);

  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    const id = projectId || selectedProject?.id;
    console.log(selectedProject)
    if (client && id) {
      refreshEnvironments(id);
    }
  }, [client, projectId, selectedProject?.id]);

  useEffect(() => {
    if (environments.length > 0 && !selectedEnvironment) {
      const defaultEnv = environments.find(env => env.isDefault) || environments[0];
      setSelectedEnvironment(defaultEnv);
    }
  }, [environments, selectedEnvironment]);

  const refreshEnvironments = async (projectIdToUse?: string) => {
    const id = projectIdToUse || projectId || selectedProject?.id;

    if (!client || !id) return;
    setIsLoading(true);
    setError(null);

    try {
      const result = await client.projects(id).listEnvironments();
      setEnvironments(result.items);

      if (selectedEnvironment) {
        const updatedSelectedEnv = result.items.find(e => e.id === selectedEnvironment.id);
        if (updatedSelectedEnv) {
          setSelectedEnvironment(updatedSelectedEnv);
        } else if (result.items.length > 0) {
          const defaultEnv = result.items.find(env => env.isDefault) || result.items[0];
          setSelectedEnvironment(defaultEnv);
        } else {
          setSelectedEnvironment(null);
        }
      }
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to fetch environments'));
      console.error('Failed to fetch environments:', err);
    } finally {
      setIsLoading(false);
    }
  };

  const selectEnvironment = (environmentId: string) => {
    const environment = environments.find(e => e.id === environmentId);
    if (environment) {
      setSelectedEnvironment(environment);
    } else {
      console.error(`Environment with ID ${environmentId} not found`);
    }
  };

  const navigateToEnvironment = (projectId: string, environmentId: string) => {
    router.push(`/project/${projectId}/${environmentId}`);
  };

  const getEnvironmentById = (environmentId: string): Environment | null => {
    return environments.find(e => e.id === environmentId) || null;
  };

  const getDefaultEnvironment = (): Environment | null => {
    return (environments.length > 0 ? environments[0] : null);
  };

  const value: EnvironmentsContextType = {
    environments,
    isLoading,
    error,
    selectedEnvironment,
    selectEnvironment,
    navigateToEnvironment,
    refreshEnvironments,
    getEnvironmentById,
    getDefaultEnvironment,
  };

  return (
    <EnvironmentsContext.Provider value={value}>
      {children}
    </EnvironmentsContext.Provider>
  );
}

export function useEnvironments() {
  const context = useContext(EnvironmentsContext);

  if (context === undefined) {
    throw new Error('useEnvironments must be used within an EnvironmentsProvider');
  }

  return context;
}
