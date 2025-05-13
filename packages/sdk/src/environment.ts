// environment.ts
import { ApiClient } from './apiClient';
import { Environment, UpdateEnvironmentInput } from './types/envirnoment';
import { Queue, CreateQueueInput } from './types/queue';
import { ListOptions, PaginatedResponse } from './types/index';
import { Queues } from './queue';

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

  /**
   * Create a new queue in this environment
   * @param input Queue details to create
   * @returns The created queue
   */
  async createQueue(input: CreateQueueInput): Promise<Queue> {
    const response = await this.apiClient.post<{ data: Queue }>(
      `/environments/${this.environmentId}/queues`,
      input
    );
    return response.data;
  }

  /**
   * List all queues for this environment
   * @param options Pagination options
   * @returns Paginated list of queues
   */
  async listQueues(options: ListOptions = {}): Promise<PaginatedResponse<Queue>> {
    const queryParams: Record<string, string> = {};
    if (options.page !== undefined) {
      queryParams.page = String(options.page);
    }
    if (options.limit !== undefined) {
      queryParams.limit = String(options.limit);
    }
    const response = await this.apiClient.get<{ data: PaginatedResponse<Queue> }>(
      `/environments/${this.environmentId}/queues`,
      queryParams
    );
    return response.data;
  }

  /**
   * Get a queue context to perform operations on a specific queue
   * @param queueId The ID of the queue
   * @returns QueueContext for the specified queue
   */
  queue(queueId: string): Queues {
    return new Queues(this.apiClient, this.environmentId, queueId);
  }
}
