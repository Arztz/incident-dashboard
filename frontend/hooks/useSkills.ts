import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { skillsApi } from '@/lib/api';
import type { 
  Skill, 
  SkillFilters, 
  SkillListResponse,
  CreateSkillInput, 
  UpdateSkillInput 
} from '@/types/skill';

/**
 * Hook to fetch skills with filters and pagination
 */
export function useSkills(filters?: SkillFilters, page?: number, pageSize?: number) {
  return useQuery({
    queryKey: ['skills', filters, page, pageSize],
    queryFn: async (): Promise<SkillListResponse> => {
      // For demo, return mock data when API is not available
      const apiUrl = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api';
      try {
        return await skillsApi.list({ ...filters, page, pageSize });
      } catch {
        // Return mock data for demo
        return {
          skills: getMockSkills(),
          total: 6,
          page: page || 1,
          pageSize: pageSize || 20,
          hasMore: false,
        };
      }
    },
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}

/**
 * Hook to fetch a single skill by ID
 */
export function useSkill(id: string) {
  return useQuery({
    queryKey: ['skill', id],
    queryFn: async (): Promise<Skill> => {
      try {
        return await skillsApi.get(id);
      } catch {
        // Return mock skill for demo
        const mockSkill = getMockSkills().find(s => s.id === id);
        if (mockSkill) return mockSkill;
        throw new Error('Skill not found');
      }
    },
    enabled: !!id,
  });
}

/**
 * Hook to create a new skill
 */
export function useCreateSkill() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (data: CreateSkillInput) => skillsApi.create(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['skills'] });
    },
  });
}

/**
 * Hook to update an existing skill
 */
export function useUpdateSkill() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateSkillInput }) =>
      skillsApi.update(id, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['skill', variables.id] });
      queryClient.invalidateQueries({ queryKey: ['skills'] });
    },
  });
}

/**
 * Hook to delete a skill
 */
export function useDeleteSkill() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (id: string) => skillsApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['skills'] });
    },
  });
}

/**
 * Hook to get skill matches for an incident
 */
export function useSkillMatches(incidentId: string) {
  return useQuery({
    queryKey: ['skill-matches', incidentId],
    queryFn: async (): Promise<{ skills: Skill[] }> => {
      try {
        return await skillsApi.match(incidentId);
      } catch {
        return { skills: getMockSkills().slice(0, 3) };
      }
    },
    enabled: !!incidentId,
  });
}

// Mock data for demo
function getMockSkills(): Skill[] {
  return [
    {
      id: 'skill-001',
      name: 'Kubernetes Administration',
      category: 'infrastructure',
      level: 'expert',
      description: 'Expert-level Kubernetes cluster management and troubleshooting',
      content: '# Kubernetes Administration\n\n## Overview\n\nThis skill covers...\n\n## Common Issues\n\n1. Pod scheduling failures\n2. Network connectivity issues\n3. Storage problems',
      tags: ['k8s', 'docker', 'containers'],
      author: { id: 'user-1', name: 'John Doe' },
      createdAt: '2024-01-15T10:00:00Z',
      updatedAt: '2024-02-20T14:30:00Z',
      incidentsHandled: 145,
      avgResponseTime: '8m',
      certifiedUsers: 12,
    },
    {
      id: 'skill-002',
      name: 'PostgreSQL Performance',
      category: 'database',
      level: 'advanced',
      description: 'PostgreSQL database optimization and performance tuning',
      content: '# PostgreSQL Performance\n\n## Query Optimization\n\nTips for optimizing slow queries...',
      tags: ['postgresql', 'database', 'performance'],
      author: { id: 'user-2', name: 'Jane Smith' },
      createdAt: '2024-01-20T09:00:00Z',
      updatedAt: '2024-03-01T11:00:00Z',
      incidentsHandled: 89,
      avgResponseTime: '12m',
      certifiedUsers: 8,
    },
    {
      id: 'skill-003',
      name: 'React Performance Optimization',
      category: 'frontend',
      level: 'advanced',
      description: 'Advanced React patterns for optimal application performance',
      content: '# React Performance Optimization\n\n## Key Techniques\n\n1. Memoization\n2. Code splitting\n3. Virtual scrolling',
      tags: ['react', 'javascript', 'performance'],
      author: { id: 'user-3', name: 'Mike Johnson' },
      createdAt: '2024-02-01T08:00:00Z',
      updatedAt: '2024-03-10T16:00:00Z',
      incidentsHandled: 67,
      avgResponseTime: '15m',
      certifiedUsers: 15,
    },
    {
      id: 'skill-004',
      name: 'AWS Lambda Functions',
      category: 'serverless',
      level: 'intermediate',
      description: 'Serverless architecture using AWS Lambda',
      content: '# AWS Lambda Functions\n\n## Best Practices\n\n1. Keep functions small\n2. Use appropriate memory settings',
      tags: ['aws', 'lambda', 'serverless'],
      author: { id: 'user-4', name: 'Sarah Wilson' },
      createdAt: '2024-02-10T12:00:00Z',
      updatedAt: '2024-03-15T10:00:00Z',
      incidentsHandled: 43,
      avgResponseTime: '20m',
      certifiedUsers: 22,
    },
    {
      id: 'skill-005',
      name: 'Redis Cache Management',
      category: 'database',
      level: 'expert',
      description: 'Redis caching strategies and troubleshooting',
      content: '# Redis Cache Management\n\n## Cache Strategies\n\n1. Cache-aside pattern\n2. Write-through\n3. Write-behind',
      tags: ['redis', 'cache', 'database'],
      author: { id: 'user-1', name: 'John Doe' },
      createdAt: '2024-02-15T14:00:00Z',
      updatedAt: '2024-03-20T09:00:00Z',
      incidentsHandled: 98,
      avgResponseTime: '10m',
      certifiedUsers: 6,
    },
    {
      id: 'skill-006',
      name: 'GraphQL API Design',
      category: 'backend',
      level: 'advanced',
      description: 'Building efficient GraphQL APIs with proper schema design',
      content: '# GraphQL API Design\n\n## Schema Design\n\nKey principles for GraphQL schema design...',
      tags: ['graphql', 'api', 'backend'],
      author: { id: 'user-5', name: 'Alex Brown' },
      createdAt: '2024-02-20T11:00:00Z',
      updatedAt: '2024-03-25T15:00:00Z',
      incidentsHandled: 35,
      avgResponseTime: '18m',
      certifiedUsers: 10,
    },
  ];
}
