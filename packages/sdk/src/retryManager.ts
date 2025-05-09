import { ApiErrorManager, MergerError, ServerUnavailableError } from "./errors";

export interface RetryConfig {
  maxRetries?: number;
  baseDelay?: number;
  maxDelay?: number;
  timeout?: number;
  retryStrategy?: 'basic' | 'exponential';
}

export class RetryManager {
  private config: Required<RetryConfig>;

  constructor(userConfig: RetryConfig = {}) {
    this.config = {
      maxRetries: userConfig.maxRetries ?? 5,
      baseDelay: userConfig.baseDelay ?? 1000,
      maxDelay: userConfig.maxDelay ?? 30000,
      timeout: userConfig.timeout ?? 10000,
      retryStrategy: userConfig.retryStrategy ?? 'exponential'
    };
  }

  async execute<T>(operation: () => Promise<T>): Promise<T> {
    let attempt = 0;
    let lastError: Error | null = null;

    while (attempt <= this.config.maxRetries) {
      try {
        const timeoutPromise = new Promise<never>((_, reject) => {
          setTimeout(() => reject(new Error('Operation timed out')), this.config.timeout);
        });

        return await Promise.race([operation(), timeoutPromise]);
      } catch (error) {
        const mergerError = await ApiErrorManager.handleError(error as Error);
        lastError = mergerError;
        attempt++;
        if (!(mergerError instanceof ServerUnavailableError)) {
          break;
        }
        if (attempt <= this.config.maxRetries) {
          let delay: number;
          if (this.config.retryStrategy === 'basic') {
            delay = this.config.baseDelay;
          } else {
            const exponentialDelay = this.config.baseDelay * Math.pow(2, attempt - 1);
            const jitter = exponentialDelay * 0.2 * Math.random();
            delay = Math.min(exponentialDelay + jitter, this.config.maxDelay);
          }
          await new Promise(resolve => setTimeout(resolve, delay));
        }
      }
    }
    if (lastError instanceof MergerError) {
      throw lastError;
    }
    throw new Error("Unexpected error");
  }
}
