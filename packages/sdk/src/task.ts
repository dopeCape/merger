import { ApiClient } from './apiClient';
import { Task, UpdateTaskInput } from './types/task';

export class Tasks {
  constructor(
    private apiClient: ApiClient,
    private queueId: string,
    private taskId: string
  ) { }

  /**
   * Get this task's details
   * @returns The requested task
   */
  async get(): Promise<Task> {
    const response = await this.apiClient.get<{ data: Task }>(
      `/queues/${this.queueId}/tasks/${this.taskId}`
    );
    return response.data;
  }

  /**
   * Update this task
   * @param input Updated task data
   * @returns The updated task
   */
  async update(input: UpdateTaskInput): Promise<Task> {
    const response = await this.apiClient.put<{ data: Task }>(
      `/queues/${this.queueId}/tasks/${this.taskId}`,
      input
    );
    return response.data;
  }

  /**
   * Delete this task
   */
  async delete(): Promise<void> {
    await this.apiClient.delete(
      `/queues/${this.queueId}/tasks/${this.taskId}`
    );
  }

  /**
   * Run this task immediately
   * @returns The updated task
   */
  async runNow(): Promise<Task> {
    const response = await this.apiClient.post<{ data: Task }>(
      `/queues/${this.queueId}/tasks/${this.taskId}/run`
    );
    return response.data;
  }
}
