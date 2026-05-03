// =============================================
// Skill Types
// =============================================

export type SkillLevel = 'beginner' | 'intermediate' | 'advanced' | 'expert';

export type SkillCategory =
  | 'infrastructure'
  | 'database'
  | 'frontend'
  | 'backend'
  | 'serverless'
  | 'security'
  | 'networking';

export interface Skill {
  id: string;
  name: string;
  category: SkillCategory;
  level: SkillLevel;
  description?: string;
  content?: string; // Markdown content for the skill
  tags?: string[];
  author?: {
    id: string;
    name: string;
    avatar?: string;
  };
  createdAt: string;
  updatedAt: string;
  // Statistics
  incidentsHandled?: number;
  avgResponseTime?: string;
  certifiedUsers?: number;
  // Linked entities
  linkedIncidents?: string[];
}

export interface CreateSkillInput {
  name: string;
  category: SkillCategory;
  level: SkillLevel;
  description?: string;
  content?: string;
  tags?: string[];
}

export interface UpdateSkillInput extends Partial<CreateSkillInput> {}

export interface SkillFilters {
  category?: SkillCategory[];
  level?: SkillLevel[];
  search?: string;
  tags?: string[];
}

export interface SkillListResponse {
  skills: Skill[];
  total: number;
  page: number;
  pageSize: number;
  hasMore: boolean;
}

export interface SkillStats {
  total: number;
  byCategory: Record<SkillCategory, number>;
  byLevel: Record<SkillLevel, number>;
  avgResponseTime: string;
}
