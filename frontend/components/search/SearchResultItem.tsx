"use client"

import { Loader2, SearchX } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import type { SearchResult, SearchTab } from "@/hooks/use-search"

interface SearchResultItemProps {
  result: SearchResult
  isSelected?: boolean
  onClick?: () => void
  showMatchType?: boolean
  highlightQuery?: string
}

export function SearchResultItem({
  result,
  isSelected,
  onClick,
  showMatchType = true,
  highlightQuery,
}: SearchResultItemProps) {
  return (
    <div
      className={cn(
        "flex items-start gap-3 p-3 rounded-lg transition-colors",
        onClick && "cursor-pointer hover:bg-muted",
        isSelected && "bg-muted"
      )}
      onClick={onClick}
      role={onClick ? "button" : undefined}
      tabIndex={onClick ? 0 : undefined}
    >
      {/* Content */}
      <div className="flex-1 min-w-0">
        {/* Title and badges */}
        <div className="flex items-center gap-2 mb-1 flex-wrap">
          <h4 className="font-medium text-sm text-foreground truncate">
            {highlightQuery ? highlightText(result.title, highlightQuery) : result.title}
          </h4>
          
          {/* Status badge */}
          <Badge variant="status" status={result.status} className="shrink-0">
            {result.status}
          </Badge>
          
          {/* Severity badge */}
          <Badge variant="severity" severity={result.severity} className="shrink-0">
            {result.severity}
          </Badge>
          
          {/* Priority indicator */}
          {result.priority === "urgent" && (
            <Badge className="bg-priority-urgent-bg text-priority-urgent shrink-0">
              ⚡ Urgent
            </Badge>
          )}
        </div>
        
        {/* Description */}
        {result.description && (
          <p className="text-sm text-muted-foreground line-clamp-2 mb-2">
            {highlightQuery ? highlightText(result.description, highlightQuery) : result.description}
          </p>
        )}
        
        {/* Metadata row */}
        <div className="flex items-center gap-3 text-xs text-muted-foreground flex-wrap">
          {/* Service tag */}
          {result.affected_service && (
            <span className="bg-muted px-1.5 py-0.5 rounded text-foreground-secondary">
              {result.affected_service}
            </span>
          )}
          
          {/* Date */}
          <span>
            {new Date(result.created_at).toLocaleDateString("en-US", {
              month: "short",
              day: "numeric",
              year: "numeric",
            })}
          </span>
          
          {/* Match type indicator */}
          {showMatchType && (
            <>
              {result.matchType === "semantic" && result.similarity !== undefined && (
                <span className="text-accent font-medium">
                  {Math.round(result.similarity * 100)}% match
                </span>
              )}
              {result.matchType === "fulltext" && (
                <span className="text-foreground-secondary">Full-text</span>
              )}
              {result.matchType === "related" && (
                <span className="text-foreground-secondary">Related</span>
              )}
            </>
          )}
        </div>
        
        {/* Tags */}
        {result.tags && result.tags.length > 0 && (
          <div className="flex items-center gap-1.5 mt-2 flex-wrap">
            {result.tags.slice(0, 3).map((tag) => (
              <span
                key={tag}
                className="text-xs bg-secondary px-1.5 py-0.5 rounded text-secondary-foreground"
              >
                {tag}
              </span>
            ))}
            {result.tags.length > 3 && (
              <span className="text-xs text-muted-foreground">
                +{result.tags.length - 3} more
              </span>
            )}
          </div>
        )}
      </div>
    </div>
  )
}

/**
 * Highlight matching text within a string
 */
function highlightText(text: string, query: string): React.ReactNode {
  if (!query || query.trim().length === 0) return text
  
  const escapedQuery = query.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")
  const regex = new RegExp(`(${escapedQuery})`, "gi")
  const parts = text.split(regex)
  
  return parts.map((part, i) => {
    if (part.toLowerCase() === query.toLowerCase()) {
      return (
        <mark
          key={i}
          className="bg-highlight-bg text-highlight-text px-0.5 rounded font-medium"
        >
          {part}
        </mark>
      )
    }
    return part
  })
}

// =============================================
// Skeleton Component
// =============================================

export function SearchResultItemSkeleton() {
  return (
    <div className="flex items-start gap-3 p-3">
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2 mb-2">
          <div className="h-4 w-48 bg-muted animate-pulse rounded" />
          <div className="h-5 w-16 bg-muted animate-pulse rounded-full" />
          <div className="h-5 w-14 bg-muted animate-pulse rounded-full" />
        </div>
        <div className="h-3 w-full bg-muted animate-pulse rounded mb-1" />
        <div className="h-3 w-3/4 bg-muted animate-pulse rounded mb-3" />
        <div className="flex items-center gap-3">
          <div className="h-3 w-20 bg-muted animate-pulse rounded" />
          <div className="h-3 w-24 bg-muted animate-pulse rounded" />
        </div>
      </div>
    </div>
  )
}