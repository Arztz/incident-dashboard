import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { incidentsApi } from '@/lib/api';
import type { 
  Incident, 
  CreateIncidentRequest, 
  UpdateIncidentRequest, 
  IncidentListParams,
} from '@/types/incident';

/**
 * Hook to fetch all incidents with optional filters
 */
export function useIncidents(params?: IncidentListParams) {
  return useQuery({
    queryKey: ['incidents', params],
    queryFn: async () => {
      // For demo, return mock data
      // In production: return incidentsApi.list(params);
      return [] as Incident[];
    },
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}

/**
 * Hook to fetch a single incident by ID
 */
export function useIncident(id: string) {
  return useQuery({
    queryKey: ['incident', id],
    queryFn: () => incidentsApi.get(id),
    enabled: !!id,
  });
}

/**
 * Hook to create a new incident
 */
export function useCreateIncident() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (data: CreateIncidentRequest) => incidentsApi.create(data),
    onSuccess: () => {
      // Invalidate the incidents list to refetch
      queryClient.invalidateQueries({ queryKey: ['incidents'] });
    },
  });
}

/**
 * Hook to update an existing incident
 */
export function useUpdateIncident() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateIncidentRequest }) =>
      incidentsApi.update(id, data),
    onSuccess: (_, variables) => {
      // Invalidate the specific incident and the list
      queryClient.invalidateQueries({ queryKey: ['incident', variables.id] });
      queryClient.invalidateQueries({ queryKey: ['incidents'] });
    },
  });
}

/**
 * Hook to delete an incident
 */
export function useDeleteIncident() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (id: string) => incidentsApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['incidents'] });
    },
  });
}

/**
 * Hook to search incidents
 */
export function useSearchIncidents(query: string, enabled = true) {
  return useQuery({
    queryKey: ['incidents', 'search', query],
    queryFn: () => incidentsApi.search(query),
    enabled: enabled && query.length > 0,
  });
}
