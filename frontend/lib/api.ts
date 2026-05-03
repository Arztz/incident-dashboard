/**
 * API client for the incident dashboard backend
 * Handles authentication with JWT token management
 */

import type {
  Incident,
  IncidentStatus,
  IncidentPriority,
  IncidentSeverity,
  IncidentListParams,
  CreateIncidentRequest,
  UpdateIncidentRequest,
} from "@/types/incident";
import type {
  Skill,
  SkillCategory,
  SkillLevel,
  CreateSkillInput,
  UpdateSkillInput,
  SkillFilters,
} from "@/types/skill";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api';

/** Token storage keys */
export const TOKEN_KEY = 'auth_access_token';

/** Get stored auth token from localStorage */
export function getAuthToken(): string | null {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem(TOKEN_KEY);
}

/** Store auth token in localStorage */
export function setAuthToken(token: string): void {
  if (typeof window === 'undefined') return;
  localStorage.setItem(TOKEN_KEY, token);
}

/** Clear auth token from localStorage */
export function clearAuthToken(): void {
  if (typeof window === 'undefined') return;
  localStorage.removeItem(TOKEN_KEY);
}

/**
 * Custom API Error class
 */
export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public code?: string
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

interface RequestOptions extends RequestInit {
  params?: Record<string, string | number | boolean>;
}

/**
 * Core fetch wrapper with auth handling
 */
async function fetchApi<T>(
  endpoint: string,
  options: RequestOptions = {}
): Promise<T> {
  const { params, ...fetchOptions } = options;

  // Build URL with query parameters
  let url = `${API_BASE_URL}${endpoint}`;
  if (params) {
    const searchParams = new URLSearchParams();
    Object.entries(params).forEach(([key, value]) => {
      searchParams.append(key, String(value));
    });
    url += `?${searchParams.toString()}`;
  }

  // Set up headers with auth token
  const headers = new Headers({
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  });

  const token = getAuthToken();
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }

  const response = await fetch(url, {
    ...fetchOptions,
    headers,
  });

  if (!response.ok) {
    let errorMessage = `HTTP ${response.status}`;
    let errorCode: string | undefined;

    try {
      const errorData = await response.json();
      errorMessage = errorData.message || errorData.error || errorMessage;
      errorCode = errorData.code;
    } catch {
      // Response body is not JSON
    }

    throw new ApiError(errorMessage, response.status, errorCode);
  }

  // Handle empty responses
  if (response.status === 204) {
    return {} as T;
  }

  return response.json();
}

// =============================================
// Auth API
// =============================================

export interface User {
  id: string;
  email: string;
  name: string;
  picture?: string;
  googleId?: string;
  role: 'admin' | 'member' | 'viewer';
  createdAt: string;
  updatedAt: string;
}

export interface LoginResponse {
  user: User;
  token: string;
}

export interface GoogleOAuthUrlResponse {
  url: string;
}

export const authApi = {
  /**
   * Login with email and password
   */
  login: (credentials: { email: string; password: string }) =>
    fetchApi<LoginResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify(credentials),
    }),

  /**
   * Get Google OAuth URL for initiating OAuth flow
   */
  getGoogleAuthUrl: () =>
    fetchApi<GoogleOAuthUrlResponse>('/auth/google/url'),

  /**
   * Handle Google OAuth callback
   */
  googleCallback: (code: string) =>
    fetchApi<LoginResponse>('/auth/google/callback', {
      method: 'POST',
      body: JSON.stringify({ code }),
    }),

  /**
   * Logout and invalidate session
   */
  logout: () =>
    fetchApi<{ message: string }>('/auth/logout', { method: 'POST' }),

  /**
   * Get current authenticated user
   */
  getCurrentUser: () =>
    fetchApi<User>('/auth/me'),
};

// =============================================
// Generic API methods
// =============================================

export const api = {
  get<T>(endpoint: string, params?: Record<string, string | number | boolean>): Promise<T> {
    return fetchApi<T>(endpoint, { method: 'GET', params });
  },

  post<T>(endpoint: string, data?: unknown): Promise<T> {
    return fetchApi<T>(endpoint, {
      method: 'POST',
      body: data ? JSON.stringify(data) : undefined,
    });
  },

  put<T>(endpoint: string, data?: unknown): Promise<T> {
    return fetchApi<T>(endpoint, {
      method: 'PUT',
      body: data ? JSON.stringify(data) : undefined,
    });
  },

  patch<T>(endpoint: string, data?: unknown): Promise<T> {
    return fetchApi<T>(endpoint, {
      method: 'PATCH',
      body: data ? JSON.stringify(data) : undefined,
    });
  },

  delete<T>(endpoint: string): Promise<T> {
    return fetchApi<T>(endpoint, { method: 'DELETE' });
  },
};

// =============================================
// Domain-specific APIs
// =============================================

/**
 * Map raw API response to typed Incident (handles snake_case from backend)
 */
function mapIncident(raw: Record<string, unknown>): Incident {
  return {
    id: String(raw.id),
    title: String(raw.title),
    description: raw.description ? String(raw.description) : undefined,
    status: raw.status as IncidentStatus,
    priority: raw.priority as IncidentPriority,
    severity: raw.severity as IncidentSeverity,
    affected_service: raw.affected_service ? String(raw.affected_service) : undefined,
    tags: Array.isArray(raw.tags) ? raw.tags.map(String) : [],
    resolution: raw.resolution ? String(raw.resolution) : undefined,
    created_by: raw.created_by ? String(raw.created_by) : "",
    assigned_to: raw.assigned_to ? String(raw.assigned_to) : undefined,
    created_at: String(raw.created_at),
    updated_at: String(raw.updated_at || raw.created_at),
    resolved_at: raw.resolved_at ? String(raw.resolved_at) : undefined,
  };
}

export interface IncidentsListResponse {
  incidents: Incident[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
  stats?: {
    total: number;
    open: number;
    investigating: number;
    resolved: number;
  };
}

export const incidentsApi = {
  list: (params?: IncidentListParams): Promise<IncidentsListResponse> => {
    // Convert IncidentListParams to Record<string, string | number | boolean>
    const queryParams: Record<string, string | number | boolean> = {}
    if (params) {
      if (params.page !== undefined) queryParams.page = params.page
      if (params.pageSize !== undefined) queryParams.pageSize = params.pageSize
      if (params.status !== undefined) queryParams.status = params.status
      if (params.priority !== undefined) queryParams.priority = params.priority
      if (params.severity !== undefined) queryParams.severity = params.severity
      if (params.service !== undefined) queryParams.service = params.service
    }
    return fetchApi<IncidentsListResponse>('/incidents', {
      params: Object.keys(queryParams).length > 0 ? queryParams : undefined,
    })
  },
  get: (id: string): Promise<Incident> =>
    fetchApi<Record<string, unknown>>(`/incidents/${id}`).then(mapIncident),

  create: (data: CreateIncidentRequest): Promise<Incident> =>
    fetchApi<Record<string, unknown>>('/incidents', {
      method: 'POST',
      body: JSON.stringify(data),
    }).then(mapIncident),

  update: (id: string, data: UpdateIncidentRequest): Promise<Incident> =>
    fetchApi<Record<string, unknown>>(`/incidents/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }).then(mapIncident),

  delete: (id: string): Promise<{ message: string }> =>
    fetchApi<{ message: string }>(`/incidents/${id}`, { method: 'DELETE' }),

  search: (query: string): Promise<{ incidents: unknown[] }> =>
    fetchApi<{ incidents: unknown[] }>('/incidents/search', { params: { q: query } }),

  /** Link a skill to an incident */
  linkSkill: (incidentId: string, skillId: string): Promise<void> =>
    fetchApi<void>(`/incidents/${incidentId}/skills`, {
      method: 'POST',
      body: JSON.stringify({ skill_id: skillId }),
    }),

  /** Unlink a skill from an incident */
  unlinkSkill: (incidentId: string, skillId: string): Promise<void> =>
    fetchApi<void>(`/incidents/${incidentId}/skills/${skillId}`, {
      method: 'DELETE',
    }),
};

export const skillsApi = {
  list: (params?: SkillFilters & { page?: number; pageSize?: number }) => {
    const queryParams: Record<string, string | number | boolean> = {};
    if (params) {
      if (params.category?.length) queryParams.category = params.category.join(',');
      if (params.level?.length) queryParams.level = params.level.join(',');
      if (params.search) queryParams.search = params.search;
      if (params.page !== undefined) queryParams.page = params.page;
      if (params.pageSize !== undefined) queryParams.pageSize = params.pageSize;
    }
    return fetchApi<{ skills: Skill[]; total: number; page: number; pageSize: number; hasMore: boolean }>(
      '/skills',
      { params: Object.keys(queryParams).length > 0 ? queryParams : undefined }
    );
  },
  get: (id: string): Promise<Skill> =>
    fetchApi<Skill>(`/skills/${id}`),
  create: (data: CreateSkillInput): Promise<Skill> =>
    fetchApi<Skill>('/skills', {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  update: (id: string, data: UpdateSkillInput): Promise<Skill> =>
    fetchApi<Skill>(`/skills/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  delete: (id: string): Promise<{ message: string }> =>
    fetchApi<{ message: string }>(`/skills/${id}`, { method: 'DELETE' }),
  match: (incidentId: string): Promise<{ skills: Skill[] }> =>
    fetchApi<{ skills: Skill[] }>(`/skills/match/${incidentId}`),
  /** Link a skill to an incident */
  linkIncident: (skillId: string, incidentId: string): Promise<void> =>
    fetchApi<void>(`/skills/${skillId}/incidents`, {
      method: 'POST',
      body: JSON.stringify({ incident_id: incidentId }),
    }),
  /** Unlink an incident from a skill */
  unlinkIncident: (skillId: string, incidentId: string): Promise<void> =>
    fetchApi<void>(`/skills/${skillId}/incidents/${incidentId}`, {
      method: 'DELETE',
    }),
};

export const usersApi = {
  me: () => fetchApi<User>('/users/me'),

  list: (params?: { role?: string }) =>
    fetchApi<{ users: User[] }>('/users', { params }),

  get: (id: string) =>
    fetchApi<User>(`/users/${id}`),
};

export default api;
