export type PaginatedResponse<T> = {
  items: T[];
  totalCount: number;
  totalPages: number;
  page: number;
  limit: number;
}

export interface ListOptions {
  page?: number;
  limit?: number;
}
