'use client';

import React, { createContext, useContext, useState, useEffect, ReactNode } from 'react';
import { useMerger } from '@/lib/hooks/useMerger';
import { Project, CreateProjectInput, UpdateProjectInput } from '@merger/sdk';

interface ProjectsContextType {
  projects: Project[];
  totalProjects: number;

  isLoading: boolean;
  isCreating: boolean;
  isUpdating: boolean;

  error: Error | null;

  createProject: (input: CreateProjectInput) => Promise<Project>;
  updateProject: (id: string, input: UpdateProjectInput) => Promise<Project>;
  refreshProjects: () => Promise<void>;

  isOnboarded: boolean;
}

const ProjectsContext = createContext<ProjectsContextType | undefined>(undefined);

interface ProjectsProviderProps {
  children: ReactNode;
}

export function ProjectsProvider({ children }: ProjectsProviderProps) {
  const client = useMerger();

  const [projects, setProjects] = useState<Project[]>([]);
  const [totalProjects, setTotalProjects] = useState<number>(0);

  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [isCreating, setIsCreating] = useState<boolean>(false);
  const [isUpdating, setIsUpdating] = useState<boolean>(false);

  const [error, setError] = useState<Error | null>(null);

  const isOnboarded = projects.length > 0;

  useEffect(() => {
    if (client) {
      refreshProjects();
    }
  }, [client]);

  const refreshProjects = async () => {
    if (!client) return;

    setIsLoading(true);
    setError(null);

    try {
      const result = await client.listProjects();
      setProjects(result.items);
      setTotalProjects(result.totalCount);
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to fetch projects'));
      console.error('Failed to fetch projects:', err);
    } finally {
      setIsLoading(false);
    }
  };

  const createProject = async (input: CreateProjectInput): Promise<Project> => {
    if (!client) throw new Error('Client not initialized');

    setIsCreating(true);
    setError(null);

    try {
      const newProject = await client.createProject(input);

      setProjects(prev => [newProject, ...prev]);
      setTotalProjects(prev => prev + 1);

      return newProject;
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to create project'));
      console.error('Failed to create project:', err);
      throw err;
    } finally {
      setIsCreating(false);
    }
  };

  const updateProject = async (id: string, input: UpdateProjectInput): Promise<Project> => {
    if (!client) throw new Error('Client not initialized');

    setIsUpdating(true);
    setError(null);

    try {
      const updatedProject = await client.projects(id).update(input);

      setProjects(prev =>
        prev.map(project => project.id === id ? updatedProject : project)
      );

      return updatedProject;
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to update project'));
      console.error('Failed to update project:', err);
      throw err;
    } finally {
      setIsUpdating(false);
    }
  };



  const value: ProjectsContextType = {
    projects,
    totalProjects,
    isLoading,
    isCreating,
    isUpdating,
    error,
    createProject,
    updateProject,
    refreshProjects,
    isOnboarded,
  };

  return (
    <ProjectsContext.Provider value={value}>
      {children}
    </ProjectsContext.Provider>
  );
}

export function useProjects() {
  const context = useContext(ProjectsContext);

  if (context === undefined) {
    throw new Error('useProjects must be used within a ProjectsProvider');
  }

  return context;
}
