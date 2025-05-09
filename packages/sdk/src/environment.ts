// environmentContext.ts
import { ApiClient } from './apiClient';
import { Environment, UpdateEnvironmentInput } from './types/envirnoment';

export class Environments {
  constructor(
    private apiClient: ApiClient,
    private projectId: string,
    private environmentId: string
  ) { }

  /**
   * Get this environment's details
   * @returns The requested environment
   */
  async get(): Promise<Environment> {
    const response = await this.apiClient.get<{ data: Environment }>(
      `/projects/${this.projectId}/environments/${this.environmentId}`
    );
    return response.data;
  }

  /**
   * Update this environment
   * @param input Updated environment data
   * @returns The updated environment
   */
  async update(input: UpdateEnvironmentInput): Promise<Environment> {
    const response = await this.apiClient.put<{ data: Environment }>(
      `/projects/${this.projectId}/environments/${this.environmentId}`,
      input
    );
    return response.data;
  }


}
