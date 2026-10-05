import type { AuthResponse, Role, RoleName, SetupStatusResponse, User, Application } from '../types';

const API_BASE = '/api/v1';

class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

function getAuthHeader(): Record<string, string> {
  const token = localStorage.getItem('analytics_auth_token');
  if (token) {
    return { Authorization: `Bearer ${token}` };
  }
  return {};
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = {
    'Content-Type': 'application/json',
    ...getAuthHeader(),
    ...options.headers,
  };

  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  if (!response.ok) {
    let errorMsg = `HTTP Error ${response.status}`;
    try {
      const data = await response.json();
      if (data && data.error) {
        errorMsg = data.error;
      }
    } catch {
      // fallback to status text
      errorMsg = response.statusText || errorMsg;
    }
    throw new ApiError(errorMsg, response.status);
  }

  // Handle 204 No Content
  if (response.status === 204) {
    return {} as T;
  }

  return response.json() as Promise<T>;
}

export const api = {
  // Setup & Auth
  async getSetupStatus(): Promise<SetupStatusResponse> {
    return request<SetupStatusResponse>('/auth/setup-status');
  },

  async setupInitialAdmin(data: { email: string; password: string; full_name?: string }): Promise<AuthResponse> {
    return request<AuthResponse>('/auth/setup', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },

  async login(data: { email: string; password: string }): Promise<AuthResponse> {
    return request<AuthResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },

  async getMe(): Promise<User> {
    return request<User>('/auth/me');
  },

  // Users Management
  async listUsers(): Promise<User[]> {
    return request<User[]>('/users');
  },

  async getUser(id: string): Promise<User> {
    return request<User>(`/users/${id}`);
  },

  async createUser(data: { email: string; password: string; full_name?: string; role?: RoleName }): Promise<User> {
    return request<User>('/users', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },

  async updateUserRole(id: string, role: RoleName): Promise<{ status: string }> {
    return request<{ status: string }>(`/users/${id}/role`, {
      method: 'PUT',
      body: JSON.stringify({ role }),
    });
  },

  async updateUserStatus(id: string, isActive: boolean): Promise<{ status: string }> {
    return request<{ status: string }>(`/users/${id}/status`, {
      method: 'PUT',
      body: JSON.stringify({ is_active: isActive }),
    });
  },

  async listRoles(): Promise<Role[]> {
    return request<Role[]>('/roles');
  },

  // Applications
  async listApps(): Promise<Application[]> {
    return request<Application[]>('/apps');
  },

  async createApp(data: { name: string; description?: string; type?: string }): Promise<Application> {
    return request<Application>('/apps', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },
};
