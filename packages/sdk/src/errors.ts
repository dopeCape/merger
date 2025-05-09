export class MergerError extends Error {
  private data: Record<string, unknown> = {};

  constructor(message: string, data?: Record<string, unknown>) {
    super(message);
    this.name = 'MergerError';
    this.data = data || {};
  }

  getData(): Record<string, unknown> {
    return this.data;
  }
}
export class QuotaExceededError extends MergerError {
  private quotaReset: Date;

  constructor(message: string, quotaReset?: string) {
    super(message);
    this.name = 'QuotaExceededError';
    this.quotaReset = quotaReset ? new Date(quotaReset) : new Date();
  }

  getQuotaReset(): Date {
    return this.quotaReset;
  }
}

export class UnexpectedError extends MergerError {
  constructor(message: string, data?: Record<string, unknown>) {
    super(message, data);
    this.name = 'UnexpectedError';
  }
}

export class ValidationError extends MergerError {
  constructor(message: string, data: Record<string, unknown>) {
    super(message, data);
    this.name = 'ValidationError';
  }
}

export class ServerError extends MergerError {
  constructor(message: string, data?: Record<string, unknown>) {
    super(message, data);
    this.name = 'MergerInternalError';
  }
}

export class ServerUnavailableError extends MergerError {
  constructor(message: string) {
    super(message);
    this.name = 'ServerUnavailableError';
  }
}


export class RateLimitExceededError extends MergerError {
  private retryAfter: number;
  constructor(message: string, retryAfter: number) {
    super(message);
    this.name = 'RateLimitExceededError';
    this.retryAfter = retryAfter;
  }
  getRetryAfter(): number {
    return this.retryAfter;
  }
}
export class UnauthorizedError extends MergerError {
  constructor(message: string) {
    super(message);
    this.name = 'UnauthorizedError';
  }
}

export class ApiErrorManager {
  static async handleError(error: any): Promise<MergerError> {
    if (error instanceof Response) {
      const status = error.status;
      let data = {};

      try {
        const contentType = error.headers.get('content-type');
        if (contentType && contentType.includes('application/json')) {
          data = await error.clone().json();
        }
      } catch (e) {
        // for now return unexpected error when parsing fails
        return new UnexpectedError('Unexpected error');
      }

      if (status >= 400 && status < 500) {
        if (status === 401 || status === 403) {
          return new UnauthorizedError((data as any).message || 'Unauthorized');
        }
        if (status === 429) {
          const retryAfter = error.headers.get('Retry-After');
          const retrySeconds = retryAfter ? parseInt(retryAfter, 10) : 60;

          if ((data as any).error === 'quota_exceeded') {
            return new QuotaExceededError(
              (data as any).message || 'API quota exceeded',
              (data as any).quotaReset
            );
          } else {
            return new RateLimitExceededError(
              (data as any).message || 'Rate limit exceeded',
              retrySeconds
            );
          }
        }
        if (status === 422 || status === 400) {
          return new ValidationError((data as any).message || 'Validation error', data as Record<string, unknown>);
        }
        return new MergerError((data as any).message || 'Client error', data as Record<string, unknown>);
      }

      if (status >= 500) {
        if (status === 503 || status === 504) {
          return new ServerUnavailableError((data as any).message || 'Server unavailable');
        }
        return new ServerError((data as any).message || 'Server error', data as Record<string, unknown>);
      }
    }


    if (error instanceof Error) {
      if (error.message.includes('timeout') ||
        error.message.includes('network') ||
        error.message.includes('connection') ||
        error.message.includes('ECONNREFUSED') ||
        error.message.includes('failed to fetch')) {
        return new ServerUnavailableError('Network error: ' + error.message);
      }

      if (error instanceof MergerError) {
        return error;
      }
    }

    return new UnexpectedError(
      error?.message || (typeof error === 'string' ? error : 'An unexpected error occurred')
    );
  }
}
