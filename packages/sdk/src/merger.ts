import { ApiClient } from './apiClient';
import { Projects } from './projects';
import { AuthProvider } from './authProvider';
import { RetryConfig } from './retryManager';
import { ListOptions, PaginatedResponse } from './types/index';
import {
  CreateProjectInput, Project,
} from "./types/project"

export interface MergerConfig {
  url: string;
  authProvider: AuthProvider;
  retry?: RetryConfig;
}

/** 
 * Main Merger SDK class
 * 
 * @example
 * ```typescript
 * // Create with API key auth
 * const merger = new Merger({
 *   url: "https://api.yourapp.com",
 *   authProvider: new ApiKeyAuthProvider("your-api-key")
 * });
 * 
 * // Create a project
 * const project = await merger.createProject({ name: "My Project" });
 * 
 * // Access a specific project
 * await merger.projects(projectId).update({ name: "Updated Name" });
 * 
 * // Work with environments
 * await merger.projects(projectId).createEnvironment({ name: "Production" });
 * await merger.projects(projectId).environment(envId).update({ name: "Updated Env" });
 * ```
 */
export class Merger {
  private apiClient: ApiClient;

  constructor(config: MergerConfig) {
    this.apiClient = new ApiClient({
      baseUrl: config.url,
      authProvider: config.authProvider,
      ...config.retry
    });
  }

  /**
   * Create a new project
   * @param input Project details to create
   * @returns The created project
   * @description This method creates a new project with 2 evironments: "development" and "production"
   */
  async createProject(input: CreateProjectInput): Promise<Project> {
    const response = await this.apiClient.post<{ data: Project }>('/projects', input);
    return response.data;
  }

  /**
   * List all projects for the authenticated user
   * @param options Pagination options
   * @returns Paginated list of projects
   */
  async listProjects(options: ListOptions = {}): Promise<PaginatedResponse<Project>> {
    const queryParams: Record<string, string> = {};
    if (options.page !== undefined) {
      queryParams.page = String(options.page);
    }
    if (options.limit !== undefined) {
      queryParams.limit = String(options.limit);
    }
    const response = await this.apiClient.get<{ data: PaginatedResponse<Project> }>(
      '/projects',
      queryParams
    );
    return response.data;
  }

  /**
   * Get a project context to perform operations on a specific project
   * @param projectId The ID of the project
   * @returns ProjectContext for the specified project
   */
  projects(projectId: string): Projects {
    return new Projects(this.apiClient, projectId);
  }


}

export * from './types/index';
export * from './types/project';
export * from './types/envirnoment';
export * from "./types/queue"
export * from './authProvider';
export * from './errors';
export { Merger as default };

