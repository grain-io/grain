import React, { createContext, useContext, useEffect, useState, useCallback } from 'react';
import type { User, RoleName } from '../types';
import { api } from '../api/client';

interface AuthContextType {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  needsSetup: boolean;
  login: (email: string, password: string) => Promise<void>;
  setupAdmin: (email: string, password: string, fullName?: string) => Promise<void>;
  logout: () => void;
  refreshUser: () => Promise<void>;
  checkSetupStatus: () => Promise<boolean>;
  hasRole: (role: RoleName | RoleName[]) => boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null);
  const [token, setToken] = useState<string | null>(() => localStorage.getItem('analytics_auth_token'));
  const [isLoading, setIsLoading] = useState(true);
  const [needsSetup, setNeedsSetup] = useState(false);

  const checkSetupStatus = useCallback(async (): Promise<boolean> => {
    try {
      const status = await api.getSetupStatus();
      setNeedsSetup(status.needs_setup);
      return status.needs_setup;
    } catch (err) {
      console.error('Failed to check setup status:', err);
      return false;
    }
  }, []);

  const refreshUser = useCallback(async () => {
    const savedToken = localStorage.getItem('analytics_auth_token');
    if (!savedToken) {
      setUser(null);
      return;
    }
    try {
      const me = await api.getMe();
      setUser(me);
    } catch (err) {
      console.warn('Failed to get current user with token, clearing token:', err);
      localStorage.removeItem('analytics_auth_token');
      setToken(null);
      setUser(null);
    }
  }, []);

  useEffect(() => {
    const initAuth = async () => {
      setIsLoading(true);
      try {
        const isSetupRequired = await checkSetupStatus();
        if (!isSetupRequired) {
          await refreshUser();
        }
      } finally {
        setIsLoading(false);
      }
    };

    initAuth();
  }, [checkSetupStatus, refreshUser]);

  const login = async (email: string, password: string) => {
    const resp = await api.login({ email, password });
    localStorage.setItem('analytics_auth_token', resp.token);
    setToken(resp.token);
    setUser(resp.user);
    setNeedsSetup(false);
  };

  const setupAdmin = async (email: string, password: string, fullName?: string) => {
    const resp = await api.setupInitialAdmin({ email, password, full_name: fullName });
    localStorage.setItem('analytics_auth_token', resp.token);
    setToken(resp.token);
    setUser(resp.user);
    setNeedsSetup(false);
  };

  const logout = () => {
    localStorage.removeItem('analytics_auth_token');
    setToken(null);
    setUser(null);
  };

  const hasRole = (roles: RoleName | RoleName[]): boolean => {
    if (!user) return false;
    if (Array.isArray(roles)) {
      return roles.includes(user.role);
    }
    return user.role === roles;
  };

  return (
    <AuthContext.Provider
      value={{
        user,
        token,
        isAuthenticated: !!user && !!token,
        isLoading,
        needsSetup,
        login,
        setupAdmin,
        logout,
        refreshUser,
        checkSetupStatus,
        hasRole,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = (): AuthContextType => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};
