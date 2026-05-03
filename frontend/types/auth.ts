/**
 * Authentication Types
 * Defines the types for authentication-related data structures
 */

export interface User {
  id: string;
  email: string;
  name: string;
  picture?: string;
  googleId?: string;
  role: UserRole;
  createdAt: Date;
  updatedAt: Date;
}

export type UserRole = 'admin' | 'member' | 'viewer';

export interface AuthTokens {
  accessToken: string;
  refreshToken?: string;
  expiresAt: number;
}

export interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
}

export interface LoginCredentials {
  email: string;
  password: string;
}

export interface LoginResponse {
  user: User;
  tokens: AuthTokens;
}

export interface GoogleOAuthUrlResponse {
  url: string;
}

export interface AuthSession {
  user: User;
  tokens: AuthTokens;
}
