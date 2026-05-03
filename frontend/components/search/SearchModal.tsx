"use client"

import { useState, useEffect, useRef, useCallback } from "react"
import { useRouter } from "next/navigation"
import { Search, X, Loader2, ArrowRight, Command, Clock } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { useSearch, type SearchResult, type SearchTab } from "@/hooks/use-search"
import { cn } from "@/lib/utils"

interface SearchModalProps {
  isOpen: boolean
  onClose: () => void
}

const TABS: { id: SearchTab; label: string }[] = [
  { id: "all", label: "All" },
  { id: "fulltext", label: "Full-text" },
  { id: "semantic", label: "Semantic" },
  { id: "related", label: "Related" },
]

const KBD_CLASS = "inline-flex items-center justify-center rounded border bg-muted px-1.5 text-xs font-medium min-w-[1.5rem]"

export function SearchModal({ isOpen, onClose }: SearchModalProps) {
  const router = useRouter()
  const inputRef = useRef<HTMLInputElement>(null)
  const [query, setQuery] = useState("")
  const [activeTab, setActiveTab] = useState<SearchTab>("all")
  const [selectedIndex, setSelectedIndex] = useState(0)
  
  const { results, isLoading, error } = useSearch(query, activeTab)
  
  // Filter results by tab (computed early to use in effects)
  const filteredResults = activeTab === "all" 
    ? results 
    : results.filter((r) => r.matchType === activeTab)
  
  // Focus input when modal opens
  useEffect(() => {
    if (isOpen && inputRef.current) {
      inputRef.current.focus()
    }
  }, [isOpen])
  
  // Reset state when modal opens/closes
  useEffect(() => {
    if (!isOpen) {
      setQuery("")
      setActiveTab("all")
      setSelectedIndex(0)
    }
  }, [isOpen])
  
  // Reset selected index when results change
  useEffect(() => {
    setSelectedIndex(0)
  }, [results])
  
  const navigateToIncident = useCallback((id: string) => {
    onClose()
    router.push(`/incidents/${id}`)
  }, [router, onClose])
  
  // Keyboard shortcut handler
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      // Cmd+K or Ctrl+K to toggle
      if ((e.metaKey || e.ctrlKey) && e.key === "k") {
        e.preventDefault()
        if (isOpen) {
          onClose()
        }
      }
      
      // Don't handle if modal is not open
      if (!isOpen) return
      
      // Escape to close
      if (e.key === "Escape") {
        e.preventDefault()
        onClose()
        return
      }
      
      // Arrow down to navigate
      if (e.key === "ArrowDown") {
        e.preventDefault()
        setSelectedIndex((prev) => Math.min(prev + 1, filteredResults.length - 1))
        return
      }
      
      // Arrow up to navigate
      if (e.key === "ArrowUp") {
        e.preventDefault()
        setSelectedIndex((prev) => Math.max(prev - 1, 0))
        return
      }
      
      // Enter to select
      if (e.key === "Enter" && filteredResults.length > 0) {
        e.preventDefault()
        const selected = filteredResults[selectedIndex]
        if (selected) {
          navigateToIncident(selected.id)
        }
        return
      }
    }
    
    document.addEventListener("keydown", handleKeyDown)
    return () => document.removeEventListener("keydown", handleKeyDown)
  }, [isOpen, onClose, filteredResults, selectedIndex, navigateToIncident])
  
  // Get tab counts
  const getTabCount = (tab: SearchTab): number => {
    if (tab === "all") {
      return results.length
    }
    return results.filter((r) => r.matchType === tab).length
  }
  
  if (!isOpen) return null
  
  return (
    <>
      {/* Backdrop */}
      <div
        className="fixed inset-0 bg-black/50 backdrop-blur-sm z-50"
        onClick={onClose}
        aria-hidden="true"
      />
      
      {/* Modal */}
      <div className="fixed left-1/2 top-[20%] -translate-x-1/2 z-50 w-full max-w-2xl mx-4">
        <div className="bg-background rounded-xl shadow-2xl border border-border overflow-hidden">
          {/* Search Input */}
          <div className="flex items-center gap-3 p-4 border-b border-border">
            <Search className="h-5 w-5 text-muted-foreground shrink-0" />
            <input
              ref={inputRef}
              type="text"
              placeholder="Search incidents, skills, and more..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              className="flex-1 bg-transparent outline-none text-base text-foreground placeholder:text-muted-foreground"
              aria-label="Search"
              role="combobox"
              aria-expanded={results.length > 0}
              aria-autocomplete="list"
            />
            {isLoading && (
              <Loader2 className="h-4 w-4 animate-spin text-muted-foreground shrink-0" />
            )}
            {query && !isLoading && (
              <button
                onClick={() => setQuery("")}
                className="p-1 hover:bg-muted rounded"
                aria-label="Clear search"
              >
                <X className="h-4 w-4 text-muted-foreground" />
              </button>
            )}
            <kbd className={KBD_CLASS}>esc</kbd>
          </div>
          
          {/* Tabs */}
          <div className="flex items-center gap-1 px-4 py-2 border-b border-border bg-muted/30">
            {TABS.map((tab) => {
              const count = getTabCount(tab.id)
              return (
                <button
                  key={tab.id}
                  onClick={() => setActiveTab(tab.id)}
                  className={cn(
                    "px-3 py-1.5 text-sm font-medium rounded-md transition-colors",
                    activeTab === tab.id
                      ? "bg-background text-foreground shadow-sm"
                      : "text-muted-foreground hover:text-foreground hover:bg-muted"
                  )}
                >
                  {tab.label}
                  {count > 0 && (
                    <Badge variant="secondary" className="ml-1.5">
                      {count}
                    </Badge>
                  )}
                </button>
              )
            })}
            
            <div className="ml-auto">
              <button
                onClick={() => {
                  onClose()
                  router.push(`/search?q=${encodeURIComponent(query)}`)
                }}
                className="flex items-center gap-1.5 px-3 py-1.5 text-sm text-muted-foreground hover:text-foreground transition-colors"
              >
                View all results
                <ArrowRight className="h-4 w-4" />
              </button>
            </div>
          </div>
          
          {/* Results */}
          <div className="max-h-[400px] overflow-y-auto">
            {error && (
              <div className="p-4 text-sm text-destructive">
                <p className="font-medium">Search failed</p>
                <p className="text-muted-foreground mt-1">{error}</p>
              </div>
            )}
            
            {!error && query && !isLoading && filteredResults.length === 0 && (
              <div className="p-8 text-center">
                <div className="inline-flex items-center justify-center w-12 h-12 rounded-full bg-muted mb-4">
                  <Search className="h-6 w-6 text-muted-foreground" />
                </div>
                <p className="text-foreground font-medium">No results found</p>
                <p className="text-muted-foreground text-sm mt-1">
                  Try different keywords or adjust your filters
                </p>
              </div>
            )}
            
            {!error && !query && (
              <div className="p-4">
                <p className="text-xs text-muted-foreground uppercase tracking-wide mb-3 flex items-center gap-2">
                  <Clock className="h-3.5 w-3.5" />
                  Recent searches
                </p>
                <div className="text-sm text-muted-foreground text-center py-4">
                  Start typing to search incidents and skills
                </div>
              </div>
            )}
            
            {!error && filteredResults.length > 0 && (
              <ul className="py-2" role="listbox">
                {filteredResults.map((result, index) => (
                  <li
                    key={result.id}
                    role="option"
                    aria-selected={index === selectedIndex}
                    className={cn(
                      "mx-2 rounded-lg transition-colors cursor-pointer",
                      index === selectedIndex && "bg-muted"
                    )}
                    onClick={() => navigateToIncident(result.id)}
                    onMouseEnter={() => setSelectedIndex(index)}
                  >
                    <SearchResultItemContent result={result} />
                  </li>
                ))}
              </ul>
            )}
          </div>
          
          {/* Footer */}
          <div className="flex items-center justify-between px-4 py-3 border-t border-border bg-muted/30 text-xs text-muted-foreground">
            <div className="flex items-center gap-4">
              <span className="flex items-center gap-1">
                <kbd className={KBD_CLASS}>↑</kbd>
                <kbd className={KBD_CLASS}>↓</kbd>
                <span className="ml-1">navigate</span>
              </span>
              <span className="flex items-center gap-1">
                <kbd className={KBD_CLASS}>↵</kbd>
                <span className="ml-1">select</span>
              </span>
            </div>
            <div className="flex items-center gap-1">
              <kbd className={KBD_CLASS}>
                <Command className="h-3 w-3" />
              </kbd>
              <kbd className={KBD_CLASS}>K</kbd>
              <span className="ml-1">to toggle</span>
            </div>
          </div>
        </div>
      </div>
    </>
  )
}

interface SearchResultItemContentProps {
  result: SearchResult
}

function SearchResultItemContent({ result }: SearchResultItemContentProps) {
  return (
    <div className="flex items-start gap-3 p-3">
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2 mb-1 flex-wrap">
          <h4 className="font-medium text-sm text-foreground truncate">
            {result.title}
          </h4>
          <Badge variant="status" status={result.status} className="shrink-0">
            {result.status}
          </Badge>
          <Badge variant="severity" severity={result.severity} className="shrink-0">
            {result.severity}
          </Badge>
          {result.priority === "urgent" && (
            <Badge className="bg-priority-urgent-bg text-priority-urgent shrink-0">
              ⚡ Urgent
            </Badge>
          )}
        </div>
        {result.description && (
          <p className="text-sm text-muted-foreground line-clamp-2 mb-2">
            {result.description}
          </p>
        )}
        <div className="flex items-center gap-3 text-xs text-muted-foreground flex-wrap">
          {result.affected_service && (
            <span className="bg-muted px-1.5 py-0.5 rounded">
              {result.affected_service}
            </span>
          )}
          <span>{new Date(result.created_at).toLocaleDateString()}</span>
          {result.matchType === "semantic" && result.similarity !== undefined && (
            <span className="text-accent">
              {Math.round(result.similarity * 100)}% match
            </span>
          )}
          {result.matchType === "fulltext" && (
            <span className="text-foreground-secondary">Full-text</span>
          )}
          {result.matchType === "related" && (
            <span className="text-foreground-secondary">Related</span>
          )}
        </div>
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

// Export as both SearchModal and default
export { SearchResultItemContent as SearchResultItem }