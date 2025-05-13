// auth/authProvider.ts

import { MergerError } from "./errors";

/**
 * @description Auth provider that uses browser cookies for authentication.
 * Automatically sends HTTP-only cookies with requests.
 * 
 * ```typescript
 * new Merger({
 *    authProvider: new CookieAuthProvider(),
 *    url: "<url>"
 * })
 * ```
 */
class CookieAuthProvider implements AuthProvider {
  constructor() {
    // Check if we're in a browser environment
    if (typeof window === 'undefined' || typeof document === 'undefined') {
      console.warn('CookieAuthProvider: This provider is designed for browser environments. Cookies may not work properly in Node.js.');
    }
  }

  getAuthHeader() {
    // Return empty object - cookies will be sent automatically
    return {};
  }

  shouldIncludeCredentials() {
    return true;
  }
}

/**
 * @description Auth provider for environments where you have access to the JWT token.
 * Useful for server-side rendering or when tokens are stored in accessible storage.
 * 
 * ```typescript
 * new Merger({
 *    authProvider: new JWTAuthProvider(() => localStorage.getItem('jwt'))
 *    url: "<url>"
 * })
 * ```
 */
class JWTAuthProvider implements AuthProvider {
  private tokenProvider: () => string;

  constructor(tokenProvider: () => string) {
    this.tokenProvider = tokenProvider;
  }

  getAuthHeader() {
    const token = this.tokenProvider();
    if (!token) {
      throw new MergerError('JWT token not found');
    }
    return {
      "Authorization": `Bearer ${token}`
    };
  }

  shouldIncludeCredentials() {
    return false;
  }

}

/**
 * @description Auth provider for server-side applications that use API keys.
 */
class ApiKeyAuthProvider implements AuthProvider {
  constructor(private apiKey: string) {
    if (typeof window !== 'undefined' || typeof document !== 'undefined') {
      throw new Error(
        'Security Error: ApiKeyAuthProvider should not be used in browser environments. ' +
        'API keys should only be used in server-side environments. ' +
        'Use CookieAuthProvider or JWTAuthProvider for browser-based applications instead.'
      );
    }

    if (!apiKey || apiKey.trim() === '') {
      throw new Error('API key cannot be empty');
    }
  }

  getAuthHeader() {
    return {
      "Authorization": `Bearer ${this.apiKey}`
    };
  }

  shouldIncludeCredentials() {
    return false;
  }

}

interface AuthProvider {
  getAuthHeader: () => Record<string, string>;
  shouldIncludeCredentials?: () => boolean;
}

export { JWTAuthProvider, ApiKeyAuthProvider, CookieAuthProvider, AuthProvider };
