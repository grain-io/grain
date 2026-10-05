export type RoleName = 'admin' | 'manager' | 'analyst' | 'viewer';

export type Permission =
  | 'users:read'
  | 'users:write'
  | 'users:delete'
  | 'events:read'
  | 'events:write'
  | 'apps:manage'
  | 'campaigns:read'
  | 'campaigns:write'
  | 'reports:read'
  | '*';

export interface Role {
  name: RoleName;
  description?: string;
  permissions: Permission[];
}

export interface User {
  id: string;
  email: string;
  full_name?: string;
  role: RoleName;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface SetupStatusResponse {
  needs_setup: boolean;
  user_count: number;
}

export interface Application {
  id: string;
  name: string;
  description?: string;
  type?: string;
  created_at: string;
  updated_at: string;
}
