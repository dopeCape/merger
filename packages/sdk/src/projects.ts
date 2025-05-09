import { ApiClient } from './apiClient';
import { Environments } from './environment';
import {
  Project,
  UpdateProjectInput,
} from './types/project';
import {
  ListOptions,
  PaginatedResponse
} from "./types/index"
import {
  Environment,
  CreateEnvironmentInput,
} from './types/envirnoment';


export class Projects {
  constructor(
    private apiClient: ApiClient,
    private projectId: string
  ) { }

  /**
   * Get this project's details
   * @returns The requested project
   */
  async get(): Promise<Project> {
    const response = await this.apiClient.get<{ data: Project }>(
      `/projects/${this.projectId}`
    );
    return response.data;
  }

  /**
   * Update this project
   * @param input Updated project data
   * @returns The updated project
   */
  async update(input: UpdateProjectInput): Promise<Project> {
    const response = await this.apiClient.put<{ data: Project }>(
      `/projects/${this.projectId}`,
      input
    );
    return response.data;
  }


  /**
   * Create a new environment in this project
   * @param input Environment details to create
   * @returns The created environment
   */
  async createEnvironment(input: CreateEnvironmentInput): Promise<Environment> {
    const response = await this.apiClient.post<{ data: Environment }>(
      `/projects/${this.projectId}/environments`,
      input
    );
    return response.data;
  }

  /**
   * List all environments for this project
   * @param options Pagination options
   * @returns Paginated list of environments
   */
  async listEnvironments(options: ListOptions = {}): Promise<PaginatedResponse<Environment>> {
    const queryParams: Record<string, string> = {};
    if (options.page !== undefined) {
      queryParams.page = String(options.page);
    }
    if (options.limit !== undefined) {
      queryParams.limit = String(options.limit);
    }
    const response = await this.apiClient.get<{ data: PaginatedResponse<Environment> }>(
      `/projects/${this.projectId}/environments`,
      queryParams
    );
    return response.data;
  }



  /**
   * Get an environment context to perform operations on a specific environment
   * @param environmentId The ID of the environment
   * @returns EnvironmentContext for the specified environment
   */
  environment(environmentId: string): Environments {
    return new Environments(this.apiClient, this.projectId, environmentId);
  }
}
