'use client';

import { createContext, useContext, useEffect, useState, ReactNode } from 'react';
import { useRouter } from 'next/navigation';
import config from '../config';

// Define user type based on your JWT structure
interface User {
  name: string;
  id: string;
  picture: string;
  email: string;
}

interface AuthContextType {
  user: User | null;
  isLoading: boolean;
  isAuthenticated: boolean;
  login: (email: string, password: string) => Promise<void>;
  signup: (email: string, username: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  refreshUser: () => Promise<void>;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [user, setUser] = useState<User | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const router = useRouter();

  const checkJwtCookie = (): boolean => {
    if (typeof document !== 'undefined') {
      const cookies = document.cookie.split(';');
      return cookies.some(cookie => cookie.trim().startsWith('JWT='));
    }
    return false;
  };

  const checkAuth = async () => {
    try {
      setIsLoading(true);
      const response = await fetch(`${config.API_URL}/api/v1/user/me`, {
        method: 'GET',
        credentials: 'include',
      });

      if (response.ok) {
        const data = await response.json();
        if (data.success && data.data) {
          setUser(data.data);
          setIsAuthenticated(true);
          console.log("setting isAuthenticated to true");
        } else {
          setUser(null);
          setIsAuthenticated(false);
        }
      } else {
        setUser(null);
        setIsAuthenticated(false);
      }
    } catch (error) {
      console.error('Auth check failed:', error);
      setUser(null);
      setIsAuthenticated(false);
    } finally {
      setIsLoading(false);
    }
  };

  // Initial auth check
  useEffect(() => {
    checkAuth();
    //
    // // Set up an interval to periodically check authentication status
    // const intervalId = setInterval(checkAuth, 5 * 60 * 1000); // Check every 5 minutes
    //
    // // Clean up on unmount
    // return () => clearInterval(intervalId);
  }, []);

  // Login function
  const login = async (email: string, password: string) => {
    setIsLoading(true);
    try {
      const response = await fetch(`${config.API_URL}/api/v1/auth/local/login`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include', // Important to receive and store cookies
        body: JSON.stringify({ user: email, passwd: password }),
      });

      if (!response.ok) {
        const error = await response.json();
        throw new Error(error.message || 'Login failed');
      }

      await checkAuth();
      router.push('/dashboard');
    } catch (error) {
      console.error('Login error:', error);
      throw error;
    } finally {
      setIsLoading(false);
    }
  };

  // Signup function
  const signup = async (email: string, username: string, password: string) => {
    setIsLoading(true);
    try {
      const response = await fetch(`${config.API_URL}/api/v1/signup`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include', // Important to receive and store cookies
        body: JSON.stringify({
          email,
          name: username,
          password,
          salt: Math.random().toString(36).substring(2, 15), // Generate random salt
        }),
      });

      if (!response.ok) {
        const error = await response.json();
        throw new Error(error.message || 'Signup failed');
      }

      await checkAuth();
      router.push('/dashboard');
    } catch (error) {
      console.error('Signup error:', error);
      throw error;
    } finally {
      setIsLoading(false);
    }
  };

  // Logout function
  const logout = async () => {
    try {
      await fetch(`${config.API_URL}/api/v1/auth/logout`, {
        method: 'POST',
        credentials: 'include',
      });

      // Delete JWT cookie on client side
      document.cookie = "JWT=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;";

      setUser(null);
      setIsAuthenticated(false);
      router.push('/login');
    } catch (error) {
      console.error('Logout error:', error);
      // Even if the API call fails, clear the user state and cookie
      document.cookie = "JWT=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;";
      setUser(null);
      setIsAuthenticated(false);
      router.push('/login');
    }
  };

  const refreshUser = async () => {
    await checkAuth();
  };

  return (
    <AuthContext.Provider
      value={{
        user,
        isLoading,
        isAuthenticated,
        login,
        signup,
        logout,
        refreshUser,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};
