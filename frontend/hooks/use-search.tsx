"use client"

import { useState, useEffect } from "react"
import { useDebounce } from "./useDebounce"
import { api } from "@/lib/api"
import type { IncidentStatus, IncidentSeverity, IncidentPriority } from "@/types/incident"

// =============================================
// Types
// =============================================

export type SearchTab = "all" | "fulltext" | "semantic" | "related"

export interface SearchResult {
  id: string
  title: string
  description?: string
  status: IncidentStatus
  priority: IncidentPriority
  severity: IncidentSeverity
  affected_service?: string
  tags: string[]
  created_at: string
  matchType: "fulltext" | "semantic" | "related"
  similarity?: number // Only for semantic matches (0-1)
}

export interface SearchResponse {
  query: string
  results: SearchResult[]
  total: number
  breakdown: {
    fulltext: number
    semantic: number
    related: number
  }
}

// =============================================
// API Response Types (from backend)
// =============================================

interface ApiSearchResult {
  id: string
  title: string
  description?: string
  status: IncidentStatus
  priority: IncidentPriority
  severity: IncidentSeverity
  affected_service?: string
  tags?: string[]
  created_at: string
  match_type?: "fulltext" | "semantic" | "related"
  similarity?: number
  relevance_score?: number
}

interface ApiSearchResponse {
  query: string
  results: ApiSearchResult[]
  total: number
  breakdown?: {
    fulltext?: number
    semantic?: number
    related?: number
    all?: number
  }
}

// =============================================
// Hook
// =============================================

/**
 * Search hook with debouncing and caching
 * 
 * @param query - The search query string
 * @param tab - The active search tab
 * @param options - Additional options
 * @returns Search results, loading state, and error
 */
export function useSearch(
  query: string,
  tab: SearchTab = "all",
  options: {
    debounceMs?: number
    enabled?: boolean
  } = {}
) {
  const { debounceMs = 300, enabled = true } = options
  
  // Debounce the query to avoid too many API calls
  const debouncedQuery = useDebounce(query, debounceMs)
  
  const [results, setResults] = useState<SearchResult[]>([])
  const [total, setTotal] = useState(0)
  const [breakdown, setBreakdown] = useState({
    fulltext: 0,
    semantic: 0,
    related: 0,
  })
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  
  // Reset when query changes significantly
  useEffect(() => {
    if (!debouncedQuery || debouncedQuery.trim().length === 0) {
      setResults([])
      setTotal(0)
      setError(null)
      setIsLoading(false)
      return
    }
    
    if (!enabled) return
    
    const fetchResults = async () => {
      setIsLoading(true)
      setError(null)
      
      try {
        // Call the unified search API
        const searchParams: Record<string, string | number | boolean> = {
          q: debouncedQuery,
        }
        if (tab !== "all") {
          searchParams.type = tab
        }
        const response = await api.get<ApiSearchResponse>("/search", searchParams)
        
        // Normalize results
        const normalizedResults: SearchResult[] = (response.results || []).map((result) => ({
          id: result.id,
          title: result.title,
          description: result.description,
          status: result.status,
          priority: result.priority,
          severity: result.severity,
          affected_service: result.affected_service,
          tags: result.tags || [],
          created_at: result.created_at,
          matchType: (result.match_type as "fulltext" | "semantic" | "related") || "fulltext",
          similarity: result.similarity ?? result.relevance_score,
        }))
        
        setResults(normalizedResults)
        setTotal(response.total || normalizedResults.length)
        const breakdown = response.breakdown || {
          fulltext: normalizedResults.filter((r) => r.matchType === "fulltext").length,
          semantic: normalizedResults.filter((r) => r.matchType === "semantic").length,
          related: normalizedResults.filter((r) => r.matchType === "related").length,
        }
        setBreakdown({
          fulltext: breakdown.fulltext ?? breakdown.all ?? 0,
          semantic: breakdown.semantic ?? 0,
          related: breakdown.related ?? 0,
        })
      } catch (err) {
        const message = err instanceof Error ? err.message : "Search failed"
        setError(message)
        setResults([])
        setTotal(0)
      } finally {
        setIsLoading(false)
      }
    }
    
    fetchResults()
  }, [debouncedQuery, tab, enabled])
  
  return {
    results,
    total,
    breakdown,
    isLoading,
    error,
    // Convenience method to get filtered results
    getFilteredResults: (filterTab: SearchTab) => {
      if (filterTab === "all") return results
      return results.filter((r) => r.matchType === filterTab)
    },
  }
}

// =============================================
// Search Filters Types
// =============================================

export interface SearchFilters {
  service?: string
  status?: IncidentStatus
  priority?: IncidentPriority
  severity?: IncidentSeverity
  dateFrom?: string
  dateTo?: string
  tags?: string[]
}

// =============================================
// Utility Functions
// =============================================

/**
 * Format search result for display
 */
export function formatSearchResult(result: SearchResult): string {
  const parts = [result.title]
  
  if (result.affected_service) {
    parts.push(result.affected_service)
  }
  
  if (result.description) {
    parts.push(result.description.substring(0, 100))
  }
  
  return parts.join(" - ")
}

/**
 * Get similarity label
 */
export function getSimilarityLabel(similarity: number): string {
  if (similarity >= 0.9) return "Excellent match"
  if (similarity >= 0.7) return "Strong match"
  if (similarity >= 0.5) return "Moderate match"
  return "Weak match"
}

/**
 * Highlight matching text in search results
 */
export function highlightMatch(text: string, query: string): React.ReactNode {
  if (!query) return text
  
  const regex = new RegExp(`(${query.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")})`, "gi")
  const parts = text.split(regex)
  
  return parts.map((part, i) => {
    if (part.toLowerCase() === query.toLowerCase()) {
      return (
        <mark key={i} className="bg-highlight-bg text-highlight-text px-0.5 rounded">
          {part}
        </mark>
      )
    }
    return part
  })
}