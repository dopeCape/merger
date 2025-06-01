export type ExecutionStatus = 'active' | 'success' | 'failed';

export interface Execution {
  id: string;
  task_id: string;
  status: ExecutionStatus;
  status_code: number;
  error: string;
  success_log: string;
  ran_at: string;
  completed_at: string;
  duration: number;
  created_at: string;
  updated_at: string;
}
