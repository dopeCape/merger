export interface Queue {
  id: string;
  name: string;
  priority: number;
  concurrency: number;
  environmentId: string;
  createdAt: string;
  updatedAt: string;
}

export interface CreateQueueInput {
  name: string;
  priority?: number;
  concurrency?: number;
}

export interface UpdateQueueInput {
  name?: string;
  priority?: number;
  concurrency?: number;
}
