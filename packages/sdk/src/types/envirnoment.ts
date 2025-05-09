
export interface Environment {
  id: string;
  name: string;
  projectId: string;
  description?: string;
  variables: Record<string, string>;
  config: Record<string, any>;
  isDefault: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface CreateEnvironmentInput {
  name: string;
  description?: string;
  variables?: Record<string, string>;
  config?: Record<string, any>;
  isDefault?: boolean;
}

export interface UpdateEnvironmentInput {
  name?: string;
  description?: string;
  variables?: Record<string, string>;
  config?: Record<string, any>;
  isDefault?: boolean;
}
