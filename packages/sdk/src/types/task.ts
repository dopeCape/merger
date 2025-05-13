export type TaskType = 'immediate' | 'scheduled' | 'delayed' | 'cron';
export type TaskStatus = 'pending' | 'success' | 'failed' | 'archived' | 'active';
export type WebhookTrigger = 'onSuccess' | 'onFailure' | 'both' | 'none';

export interface Task {
  id: string;
  name: string;
  payload: string;
  headers: string[];
  url: string;
  type: TaskType;
  scheduled_at: string;
  delayed_until: string;
  retries: number;
  internal_id: string;
  last_status_code: number;
  max_retries: number;
  timeout: number;
  last_error: string;
  completed_at: string;
  last_error_at: string;
  next_execution: string;
  updated_at: string;
  queue_id: string;
  status: TaskStatus;
  created_by: string;
  success_log: string;
  cron_expression: string;
  webhook_url: string;
  webhook_trigger: WebhookTrigger;
}

export interface CronTask extends Task {
  cron_expression: string;
}

export interface CreateTaskInput {
  name: string;
  url: string;
  payload?: string;
  headers?: string[];
  max_retries?: number;
  timeout?: number;
  scheduled_at?: number;
  delay_seconds?: number;
  cron_expression?: string;
  webhook_url?: string;
  webhook_trigger?: WebhookTrigger;
}

export interface UpdateTaskInput {
  name?: string;
  url?: string;
  queue_id?: string;
  payload?: string;
  headers?: string[];
  max_retries?: number;
  timeout?: number;
  status?: TaskStatus;
  cron_expression?: string;
  webhook_url?: string;
  webhook_trigger?: WebhookTrigger;
}
