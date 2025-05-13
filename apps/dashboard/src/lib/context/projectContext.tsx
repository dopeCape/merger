'use client';

import React, { createContext, useContext, useState, useEffect, ReactNode } from 'react';
import { useRouter } from 'next/navigation';
import Merger, { Project, CreateProjectInput, UpdateProjectInput, CookieAuthProvider } from '@merger/sdk';
import { useAuth } from './authContext';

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

  selectedProject: Project | null;
  selectProject: (projectId: string) => void;
  navigateToProject: (projectId: string) => void;
  getProjectById: (projectId: string) => Project | null;
}

const ProjectsContext = createContext<ProjectsContextType | undefined>(undefined);

interface ProjectsProviderProps {
  children: ReactNode;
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

export function ProjectsProvider({ children }: ProjectsProviderProps) {
  const { isAuthenticated } = useAuth();
  const router = useRouter();

  const [projects, setProjects] = useState<Project[]>([]);
  const [totalProjects, setTotalProjects] = useState<number>(0);
  const [selectedProject, setSelectedProject] = useState<Project | null>(null);

  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [isCreating, setIsCreating] = useState<boolean>(false);
  const [isUpdating, setIsUpdating] = useState<boolean>(false);
  const [error, setError] = useState<Error | null>(null);

  const isOnboarded = projects.length > 0;

  useEffect(() => {
    if (client && isAuthenticated) {
      refreshProjects();
    }
  }, [client, isAuthenticated]);

  useEffect(() => {
    if (projects.length > 0 && !selectedProject) {
      setSelectedProject(projects[0]);
    }
  }, [projects, selectedProject]);

  const refreshProjects = async () => {
    if (!client) return;

    setIsLoading(true);
    setError(null);

    try {
      const result = await client.listProjects();
      setProjects(result.items);
      setTotalProjects(result.totalCount);

      if (selectedProject) {
        const updatedSelectedProject = result.items.find(p => p.id === selectedProject.id);
        if (updatedSelectedProject) {
          setSelectedProject(updatedSelectedProject);
        } else if (result.items.length > 0) {
          setSelectedProject(result.items[0]);
        } else {
          setSelectedProject(null);
        }
      }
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

      setSelectedProject(newProject);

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

      if (selectedProject?.id === id) {
        setSelectedProject(updatedProject);
      }

      return updatedProject;
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to update project'));
      console.error('Failed to update project:', err);
      throw err;
    } finally {
      setIsUpdating(false);
    }
  };

  const selectProject = (projectId: string) => {
    const project = projects.find(p => p.id === projectId);
    if (project) {
      setSelectedProject(project);
    } else {
      console.error(`Project with ID ${projectId} not found`);
    }
  };

  const navigateToProject = (projectId: string) => {
    selectProject(projectId);
    router.push(`/project/${projectId}`);
  };

  const getProjectById = (projectId: string): Project | null => {
    return projects.find(p => p.id === projectId) || null;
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

    selectedProject,
    selectProject,
    navigateToProject,
    getProjectById,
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
