import { ApiClient } from './apiClient';
import { Queue, UpdateQueueInput } from './types/queue';
import { Task, CreateTaskInput } from './types/task';
import { ListOptions, PaginatedResponse } from './types/index';
import { Tasks } from './task';

export class Queues {
  constructor(
    private apiClient: ApiClient,
    private environmentId: string,
    private queueId: string
  ) { }

  /**
   * Get this queue's details
   * @returns The requested queue
   */
  async get(): Promise<Queue> {
    const response = await this.apiClient.get<{ data: Queue }>(
      `/environments/${this.environmentId}/queues/${this.queueId}`
    );
    return response.data;
  }

  /**
   * Update this queue
   * @param input Updated queue data
   * @returns The updated queue
   */
  async update(input: UpdateQueueInput): Promise<Queue> {
    const response = await this.apiClient.put<{ data: Queue }>(
      `/environments/${this.environmentId}/queues/${this.queueId}`,
      input
    );
    return response.data;
  }

  /**
   * Delete this queue
   */
  async delete(): Promise<void> {
    await this.apiClient.delete(
      `/environments/${this.environmentId}/queues/${this.queueId}`
    );
  }

  /**
   * Create a new task in this queue
   * @param input Task details to create
   * @returns The created task
   */
  async createTask(input: CreateTaskInput): Promise<Task> {
    const response = await this.apiClient.post<{ data: Task }>(
      `/queues/${this.queueId}/tasks`,
      input
    );
    return response.data;
  }

  /**
   * List all tasks for this queue
   * @param options Pagination options
   * @returns Paginated list of tasks
   */
  async listTasks(options: ListOptions = {}): Promise<PaginatedResponse<Task>> {
    const queryParams: Record<string, string> = {};
    if (options.page !== undefined) {
      queryParams.page = String(options.page);
    }
    if (options.limit !== undefined) {
      queryParams.limit = String(options.limit);
    }
    const response = await this.apiClient.get<{ data: PaginatedResponse<Task> }>(
      `/queues/${this.queueId}/tasks`,
      queryParams
    );
    return response.data;
  }

  /**
   * Get a task context to perform operations on a specific task
   * @param taskId The ID of the task
   * @returns TaskContext for the specified task
   */
  task(taskId: string): Tasks {
    return new Tasks(this.apiClient, this.queueId, taskId);
  }
}
