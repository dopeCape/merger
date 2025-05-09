import { AuthProvider } from "./authProvider";
import { RetryConfig, RetryManager } from "./retryManager";

type RequestMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

type ApiClientOptions = {
  baseUrl: string;
  authProvider: AuthProvider;
} & RetryConfig;

export class ApiClient {
  private baseUrl: string;
  private authProvider: AuthProvider;
  private retryManager: RetryManager;
  private apiVersion = "v1"

  constructor(opts: ApiClientOptions) {
    this.baseUrl = `${opts.baseUrl}/api/${this.apiVersion}`;
    console.log(this.baseUrl)
    this.authProvider = opts.authProvider;
    this.retryManager = new RetryManager(opts);
  }

  private async request<T = any>(
    method: RequestMethod,
    path: string,
    options: {
      queryParams?: Record<string, string>;
      body?: any;
      isProtected?: boolean;
    } = {}
  ): Promise<T> {
    const { queryParams, body, isProtected = true } = options;
    const url = new URL(`${this.baseUrl}${path}`);
    if (queryParams) {
      Object.entries(queryParams).forEach(([key, value]) =>
        url.searchParams.append(key, value)
      );
    }

    const headers: HeadersInit = {
      ...(isProtected ? this.authProvider.getAuthHeader() : {}),
      ...(body ? { 'Content-Type': 'application/json' } : {})
    };

    const shouldIncludeCredentials = this.authProvider.shouldIncludeCredentials?.() ?? false;

    const response = await this.retryManager.execute(async () => {
      const fetchResponse = await fetch(url.toString(), {
        method,
        headers,
        body: body ? JSON.stringify(body) : undefined,
        credentials: shouldIncludeCredentials ? 'include' : 'omit',
      });

      if (!fetchResponse.ok) {
        throw fetchResponse;
      }

      return fetchResponse;
    });

    const contentType = response.headers.get('content-type');
    if (contentType && contentType.includes('application/json')) {
      return response.json();
    }

    return (await response.text() as unknown) as T;
  }

  async get<T = any>(
    path: string,
    queryParams?: Record<string, string>,
    isProtected = true
  ): Promise<T> {
    return this.request<T>('GET', path, { queryParams, isProtected });
  }

  async post<T = any>(
    path: string,
    body?: any,
    queryParams?: Record<string, string>,
    isProtected = true
  ): Promise<T> {
    return this.request<T>('POST', path, { queryParams, body, isProtected });
  }

  async put<T = any>(
    path: string,
    body?: any,
    queryParams?: Record<string, string>,
    isProtected = true
  ): Promise<T> {
    return this.request<T>('PUT', path, { queryParams, body, isProtected });
  }

  async patch<T = any>(
    path: string,
    body?: any,
    queryParams?: Record<string, string>,
    isProtected = true
  ): Promise<T> {
    return this.request<T>('PATCH', path, { queryParams, body, isProtected });
  }

  async delete<T = any>(
    path: string,
    queryParams?: Record<string, string>,
    body?: any,
    isProtected = true
  ): Promise<T> {
    return this.request<T>('DELETE', path, { queryParams, body, isProtected });
  }
}
