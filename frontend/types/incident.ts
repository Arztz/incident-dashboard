/**
 * Incident type definitions for API responses and form data
 */

// =============================================
// Core Types
// =============================================

export type IncidentStatus = "open" | "investigating" | "resolved"
export type IncidentPriority = "urgent" | "normal"
export type IncidentSeverity = "critical" | "high" | "medium" | "low"

export interface Incident {
  id: string
  title: string
  description?: string
  status: IncidentStatus
  priority: IncidentPriority
  severity: IncidentSeverity
  affected_service?: string
  tags: string[]
  resolution?: string
  created_by: string
  assigned_to?: string
  created_at: string
  updated_at: string
  resolved_at?: string
}

// =============================================
// API Response Types
// =============================================

export interface IncidentListResponse {
  incidents: Incident[]
  total: number
  page: number
  page_size: number
  total_pages: number
  stats?: {
    total: number
    open: number
    investigating: number
    resolved: number
  }
}

export interface IncidentStats {
  total: number
  open: number
  investigating: number
  resolved: number
}

// =============================================
// Form Input Types
// =============================================

export interface CreateIncidentRequest {
  title: string
  description?: string
  status?: IncidentStatus
  priority?: IncidentPriority
  severity?: IncidentSeverity
  affected_service?: string
  tags?: string[]
}

export interface UpdateIncidentRequest {
  title?: string
  description?: string
  status?: IncidentStatus
  priority?: IncidentPriority
  severity?: IncidentSeverity
  affected_service?: string
  tags?: string[]
  resolution?: string
  assigned_to?: string
}

// =============================================
// Form Data Type (used by React Hook Form + Zod)
// =============================================

export interface IncidentFormData {
  title: string
  description: string
  status: IncidentStatus
  priority: IncidentPriority
  severity: IncidentSeverity
  affected_service: string
  tags: string[]
}

// =============================================
// API Query Parameters
// =============================================

export interface IncidentListParams {
  page?: number
  pageSize?: number
  status?: string
  priority?: string
  severity?: string
  service?: string
  [key: string]: string | number | boolean | undefined
}

// =============================================
// Skill Linking Types
// =============================================

export interface LinkSkillRequest {
  skill_id: string
}

export interface IncidentSkill {
  id: string
  name: string
  category: string
  level: string
}
