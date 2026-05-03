"use client"

import { SearchX, Loader2 } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { SearchResultItem, SearchResultItemSkeleton } from "./SearchResultItem"
import { cn } from "@/lib/utils"
import type { SearchResult, SearchTab } from "@/hooks/use-search"

interface SearchResultsProps {
  results: SearchResult[]
  activeTab: SearchTab
  isLoading?: boolean
  error?: string | null
  query?: string
  onResultClick?: (result: SearchResult) => void
  onTabChange?: (tab: SearchTab) => void
  showLoadMore?: boolean
  onLoadMore?: () => void
  hasMore?: boolean
}

const TABS: { id: SearchTab; label: string }[] = [
  { id: "all", label: "All Results" },
  { id: "fulltext", label: "Full-text" },
  { id: "semantic", label: "Semantic" },
  { id: "related", label: "Related" },
]

export function SearchResults({
  results,
  activeTab,
  isLoading = false,
  error,
  query,
  onResultClick,
  onTabChange,
  showLoadMore = false,
  onLoadMore,
  hasMore = false,
}: SearchResultsProps) {
  // Filter results based on active tab
  const filteredResults = activeTab === "all" 
    ? results 
    : results.filter((r) => r.matchType === activeTab)
  
  // Get counts for each tab
  const getCount = (tab: SearchTab): number => {
    if (tab === "all") return results.length
    return results.filter((r) => r.matchType === tab).length
  }
  
  return (
    <div className="space-y-4">
      {/* Tabs Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-1 border-b border-border">
          {TABS.map((tab) => {
            const count = getCount(tab.id)
            const isActive = activeTab === tab.id
            
            return (
              <button
                key={tab.id}
                onClick={() => onTabChange?.(tab.id)}
                className={cn(
                  "px-4 py-2 text-sm font-medium transition-colors relative",
                  isActive
                    ? "text-foreground"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                {tab.label}
                {count > 0 && (
                  <Badge
                    variant={isActive ? "default" : "secondary"}
                    className={cn(
                      "ml-2",
                      !isActive && "bg-muted"
                    )}
                  >
                    {count}
                  </Badge>
                )}
                
                {/* Active indicator */}
                {isActive && (
                  <span className="absolute bottom-0 left-0 right-0 h-0.5 bg-primary rounded-t" />
                )}
              </button>
            )
          })}
        </div>
        
        {/* Results count */}
        {query && (
          <p className="text-sm text-muted-foreground">
            {filteredResults.length} result{filteredResults.length !== 1 ? "s" : ""} for "{query}"
          </p>
        )}
      </div>
      
      {/* Loading State */}
      {isLoading && results.length === 0 && (
        <div className="space-y-2">
          {Array.from({ length: 5 }).map((_, i) => (
            <SearchResultItemSkeleton key={i} />
          ))}
        </div>
      )}
      
      {/* Error State */}
      {error && (
        <div className="text-center py-12">
          <div className="inline-flex items-center justify-center w-16 h-16 rounded-full bg-destructive/10 mb-4">
            <Loader2 className="h-8 w-8 text-destructive" />
          </div>
          <h3 className="text-lg font-semibold text-foreground mb-2">Search Error</h3>
          <p className="text-muted-foreground mb-4">{error}</p>
          <Button variant="outline" onClick={() => window.location.reload()}>
            Try Again
          </Button>
        </div>
      )}
      
      {/* Empty State */}
      {!isLoading && !error && filteredResults.length === 0 && (
        <div className="text-center py-12">
          <div className="inline-flex items-center justify-center w-16 h-16 rounded-full bg-muted mb-4">
            <SearchX className="h-8 w-8 text-muted-foreground" />
          </div>
          <h3 className="text-lg font-semibold text-foreground mb-2">
            {query ? "No results found" : "Start searching"}
          </h3>
          <p className="text-muted-foreground">
            {query
              ? `No incidents match "${query}". Try different keywords or filters.`
              : "Enter a search term to find incidents and skills."}
          </p>
          {query && (
            <div className="mt-4">
              <Button
                variant="outline"
                onClick={() => {
                  // Clear search
                }}
              >
                Clear Search
              </Button>
            </div>
          )}
        </div>
      )}
      
      {/* Results List */}
      {!isLoading && !error && filteredResults.length > 0 && (
        <>
          <div className="space-y-1">
            {filteredResults.map((result, index) => (
              <SearchResultItem
                key={result.id}
                result={result}
                onClick={() => onResultClick?.(result)}
                showMatchType={activeTab === "all"}
                highlightQuery={query}
              />
            ))}
          </div>
          
          {/* Load More Button */}
          {showLoadMore && hasMore && (
            <div className="flex justify-center pt-4">
              <Button
                variant="outline"
                onClick={onLoadMore}
              >
                Load More Results
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  )
}

// =============================================
// Compact Results List (for inline/dropdown use)
// =============================================

interface CompactSearchResultsProps {
  results: SearchResult[]
  maxResults?: number
  onResultClick?: (result: SearchResult) => void
  isLoading?: boolean
}

export function CompactSearchResults({
  results,
  maxResults = 5,
  onResultClick,
  isLoading = false,
}: CompactSearchResultsProps) {
  const displayedResults = results.slice(0, maxResults)
  
  if (isLoading) {
    return (
      <div className="p-4 space-y-2">
        {Array.from({ length: 3 }).map((_, i) => (
          <SearchResultItemSkeleton key={i} />
        ))}
      </div>
    )
  }
  
  if (results.length === 0) {
    return (
      <div className="p-4 text-center text-sm text-muted-foreground">
        No results found
      </div>
    )
  }
  
  return (
    <ul className="py-2" role="listbox">
      {displayedResults.map((result) => (
        <li
          key={result.id}
          className="px-2"
          role="option"
        >
          <SearchResultItem
            result={result}
            onClick={() => onResultClick?.(result)}
            showMatchType={false}
          />
        </li>
      ))}
      
      {results.length > maxResults && (
        <li className="px-2 pt-2 border-t border-border">
          <button
            className="w-full text-center text-sm text-primary hover:underline py-2"
            onClick={() => {
              // Navigate to full search page
            }}
          >
            View all {results.length} results
          </button>
        </li>
      )}
    </ul>
  )
}