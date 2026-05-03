"use client"

import { useState, useEffect } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import { Search, Loader2 } from "lucide-react"
import { Input } from "@/components/ui/input"
import { SearchResults } from "@/components/search/SearchResults"
import { SearchFilters } from "@/components/search/SearchFilters"
import { useSearch, type SearchFilters as SearchFiltersType, type SearchResult } from "@/hooks/use-search"

export default function SearchPage() {
  const router = useRouter()
  const searchParams = useSearchParams()
  
  // Get initial query from URL
  const initialQuery = searchParams.get("q") || ""
  
  const [query, setQuery] = useState(initialQuery)
  const [filters, setFilters] = useState<SearchFiltersType>({})
  
  // Search hook
  const { results, isLoading, error } = useSearch(query)
  
  // Update URL when query changes
  useEffect(() => {
    const timeout = setTimeout(() => {
      const params = new URLSearchParams()
      if (query) params.set("q", query)
      router.replace(`/search?${params.toString()}`, { scroll: false })
    }, 300)
    
    return () => clearTimeout(timeout)
  }, [query, router])
  
  // Handle result click
  const handleResultClick = (result: SearchResult) => {
    router.push(`/incidents/${result.id}`)
  }
  
  // Handle tab change (for now, just a placeholder since modal and page use same hook)
  const handleTabChange = (tab: "all" | "fulltext" | "semantic" | "related") => {
    // Tab filtering is handled by the useSearch hook based on the query
    // This could be enhanced to store tab in URL params if needed
    console.log("Tab changed:", tab)
  }
  
  return (
    <div className="flex flex-col h-full">
      {/* Page Header */}
      <header className="shrink-0 px-6 py-4 border-b border-border bg-background">
        <h1 className="text-2xl font-semibold text-foreground mb-4">Search</h1>
        
        {/* Search Input */}
        <div className="relative max-w-2xl">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-muted-foreground" />
          <Input
            type="text"
            placeholder="Search incidents and skills..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            className="pl-10 pr-12 h-12 text-base"
            aria-label="Search incidents"
          />
          {isLoading && (
            <div className="absolute right-3 top-1/2 -translate-y-1/2">
              <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
            </div>
          )}
        </div>
      </header>
      
      {/* Filters */}
      <div className="shrink-0 px-6 py-4 border-b border-border bg-background">
        <SearchFilters
          filters={filters}
          onFiltersChange={setFilters}
          className="bg-transparent border-0"
        />
      </div>
      
      {/* Results */}
      <main className="flex-1 overflow-auto px-6 py-4">
        <SearchResults
          results={results}
          activeTab="all"
          isLoading={isLoading}
          error={error}
          query={query}
          onResultClick={handleResultClick}
          onTabChange={handleTabChange}
        />
      </main>
    </div>
  )
}