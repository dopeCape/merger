import { ApiClient } from './apiClient';
import { Execution } from './types/execution';
import { ListOptions, PaginatedResponse } from './types/index';

export class Executions {
  constructor(
    private apiClient: ApiClient
  ) { }

  /**
   * Get a specific execution
   * @param executionId The ID of the execution
   * @returns The requested execution
   */
  async get(executionId: string): Promise<Execution> {
    const response = await this.apiClient.get<{ data: Execution }>(
      `/executions/${executionId}`
    );
    return response.data;
  }

  /**
   * List recent executions
   * @param options Pagination and filter options
   * @returns Paginated list of executions
   */
  async list(options: ListOptions & {
    status?: string,
    start_date?: string,
    end_date?: string
  } = {}): Promise<PaginatedResponse<Execution>> {
    const queryParams: Record<string, string> = {};
    if (options.page !== undefined) {
      queryParams.page = String(options.page);
    }
    if (options.limit !== undefined) {
      queryParams.limit = String(options.limit);
    }
    if (options.status) {
      queryParams.status = options.status;
    }
    if (options.start_date) {
      queryParams.start_date = options.start_date;
    }
    if (options.end_date) {
      queryParams.end_date = options.end_date;
    }

    const response = await this.apiClient.get<{ data: PaginatedResponse<Execution> }>(
      `/executions`,
      queryParams
    );
    return response.data;
  }
}
