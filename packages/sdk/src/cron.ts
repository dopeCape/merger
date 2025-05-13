import { ApiClient } from './apiClient';
import { CronTask, UpdateTaskInput } from './types/task';
import { ListOptions, PaginatedResponse } from './types/index';

export class Crons {
  constructor(
    private apiClient: ApiClient
  ) { }

  /**
   * List all cron tasks
   * @param options Pagination options
   * @returns Paginated list of cron tasks
   */
  async list(options: ListOptions = {}): Promise<PaginatedResponse<CronTask>> {
    const queryParams: Record<string, string> = {};
    if (options.page !== undefined) {
      queryParams.page = String(options.page);
    }
    if (options.limit !== undefined) {
      queryParams.limit = String(options.limit);
    }
    const response = await this.apiClient.get<{ data: PaginatedResponse<CronTask> }>(
      `/crons`,
      queryParams
    );
    return response.data;
  }

  /**
   * Get a specific cron task
   * @param taskId The ID of the cron task
   * @returns The requested cron task
   */
  async get(taskId: string): Promise<CronTask> {
    const response = await this.apiClient.get<{ data: CronTask }>(
      `/crons/${taskId}`
    );
    return response.data;
  }

  /**
   * Update a cron task
   * @param taskId The ID of the cron task
   * @param input Updated cron task data
   * @returns The updated cron task
   */
  async update(taskId: string, input: UpdateTaskInput): Promise<CronTask> {
    const response = await this.apiClient.put<{ data: CronTask }>(
      `/crons/${taskId}`,
      input
    );
    return response.data;
  }

  /**
   * Delete a cron task
   * @param taskId The ID of the cron task
   */
  async delete(taskId: string): Promise<void> {
    await this.apiClient.delete(
      `/crons/${taskId}`
    );
  }
}
