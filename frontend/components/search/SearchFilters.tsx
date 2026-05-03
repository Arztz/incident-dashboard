"use client"

import { useState } from "react"
import { ChevronDown, ChevronUp, X, Filter } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"
import type { SearchFilters } from "@/hooks/use-search"
import type { IncidentStatus, IncidentPriority, IncidentSeverity } from "@/types/incident"

interface SearchFiltersProps {
  filters: SearchFilters
  onFiltersChange: (filters: SearchFilters) => void
  services?: string[]
  className?: string
  showCollapsed?: boolean
}

const STATUS_OPTIONS: { value: IncidentStatus; label: string }[] = [
  { value: "open", label: "Open" },
  { value: "investigating", label: "Investigating" },
  { value: "resolved", label: "Resolved" },
]

const PRIORITY_OPTIONS: { value: IncidentPriority; label: string }[] = [
  { value: "urgent", label: "Urgent" },
  { value: "normal", label: "Normal" },
]

const SEVERITY_OPTIONS: { value: IncidentSeverity; label: string }[] = [
  { value: "critical", label: "Critical" },
  { value: "high", label: "High" },
  { value: "medium", label: "Medium" },
  { value: "low", label: "Low" },
]

export function SearchFilters({
  filters,
  onFiltersChange,
  services = [],
  className,
  showCollapsed = true,
}: SearchFiltersProps) {
  const [isCollapsed, setIsCollapsed] = useState(!showCollapsed)
  
  const activeFilterCount = Object.values(filters).filter(
    (v) => v !== undefined && v !== "" && (Array.isArray(v) ? v.length > 0 : true)
  ).length
  
  const handleFilterChange = (key: keyof SearchFilters, value: string | string[] | undefined) => {
    onFiltersChange({
      ...filters,
      [key]: value === "" ? undefined : value,
    })
  }
  
  const clearAllFilters = () => {
    onFiltersChange({})
  }
  
  const removeFilter = (key: keyof SearchFilters) => {
    const newFilters = { ...filters }
    delete newFilters[key]
    onFiltersChange(newFilters)
  }
  
  return (
    <div className={cn("bg-card border rounded-lg", className)}>
      {/* Header */}
      <div className="flex items-center justify-between px-4 py-3 border-b border-border">
        <button
          onClick={() => setIsCollapsed(!isCollapsed)}
          className="flex items-center gap-2 text-sm font-medium hover:text-foreground transition-colors"
        >
          <Filter className="h-4 w-4" />
          <span>Filters</span>
          {activeFilterCount > 0 && (
            <Badge variant="default" className="ml-1">
              {activeFilterCount}
            </Badge>
          )}
          {isCollapsed ? (
            <ChevronDown className="h-4 w-4 ml-1" />
          ) : (
            <ChevronUp className="h-4 w-4 ml-1" />
          )}
        </button>
        
        {activeFilterCount > 0 && (
          <Button
            variant="ghost"
            size="sm"
            onClick={clearAllFilters}
            className="text-muted-foreground hover:text-foreground"
          >
            Clear all
          </Button>
        )}
      </div>
      
      {/* Expanded Content */}
      {!isCollapsed && (
        <div className="p-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            {/* Service Filter */}
            {services.length > 0 && (
              <div className="space-y-1.5">
                <label className="text-sm font-medium text-foreground">Service</label>
                <Select
                  value={filters.service || ""}
                  onValueChange={(value) => handleFilterChange("service", value)}
                >
                  <SelectTrigger placeholder="All services">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="">All services</SelectItem>
                    {services.map((service) => (
                      <SelectItem key={service} value={service}>
                        {service}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}
            
            {/* Status Filter */}
            <div className="space-y-1.5">
              <label className="text-sm font-medium text-foreground">Status</label>
              <Select
                value={filters.status || ""}
                onValueChange={(value) => handleFilterChange("status", value)}
              >
                <SelectTrigger placeholder="All statuses">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All statuses</SelectItem>
                  {STATUS_OPTIONS.map((opt) => (
                    <SelectItem key={opt.value} value={opt.value}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            
            {/* Priority Filter */}
            <div className="space-y-1.5">
              <label className="text-sm font-medium text-foreground">Priority</label>
              <Select
                value={filters.priority || ""}
                onValueChange={(value) => handleFilterChange("priority", value)}
              >
                <SelectTrigger placeholder="All priorities">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All priorities</SelectItem>
                  {PRIORITY_OPTIONS.map((opt) => (
                    <SelectItem key={opt.value} value={opt.value}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            
            {/* Severity Filter */}
            <div className="space-y-1.5">
              <label className="text-sm font-medium text-foreground">Severity</label>
              <Select
                value={filters.severity || ""}
                onValueChange={(value) => handleFilterChange("severity", value)}
              >
                <SelectTrigger placeholder="All severities">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All severities</SelectItem>
                  {SEVERITY_OPTIONS.map((opt) => (
                    <SelectItem key={opt.value} value={opt.value}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            
            {/* Date Range - From */}
            <div className="space-y-1.5">
              <label className="text-sm font-medium text-foreground">Date From</label>
              <Input
                type="date"
                value={filters.dateFrom || ""}
                onChange={(e) => handleFilterChange("dateFrom", e.target.value)}
                className="w-full"
              />
            </div>
            
            {/* Date Range - To */}
            <div className="space-y-1.5">
              <label className="text-sm font-medium text-foreground">Date To</label>
              <Input
                type="date"
                value={filters.dateTo || ""}
                onChange={(e) => handleFilterChange("dateTo", e.target.value)}
                className="w-full"
              />
            </div>
          </div>
        </div>
      )}
      
      {/* Active Filter Pills */}
      {activeFilterCount > 0 && !isCollapsed && (
        <div className="px-4 pb-4">
          <div className="flex flex-wrap gap-2">
            {filters.service && (
              <FilterPill
                label={`Service: ${filters.service}`}
                onRemove={() => removeFilter("service")}
              />
            )}
            {filters.status && (
              <FilterPill
                label={`Status: ${filters.status}`}
                onRemove={() => removeFilter("status")}
              />
            )}
            {filters.priority && (
              <FilterPill
                label={`Priority: ${filters.priority}`}
                onRemove={() => removeFilter("priority")}
              />
            )}
            {filters.severity && (
              <FilterPill
                label={`Severity: ${filters.severity}`}
                onRemove={() => removeFilter("severity")}
              />
            )}
            {filters.dateFrom && (
              <FilterPill
                label={`From: ${filters.dateFrom}`}
                onRemove={() => removeFilter("dateFrom")}
              />
            )}
            {filters.dateTo && (
              <FilterPill
                label={`To: ${filters.dateTo}`}
                onRemove={() => removeFilter("dateTo")}
              />
            )}
          </div>
        </div>
      )}
    </div>
  )
}

// =============================================
// Filter Pill Component
// =============================================

interface FilterPillProps {
  label: string
  onRemove: () => void
}

function FilterPill({ label, onRemove }: FilterPillProps) {
  return (
    <span className="inline-flex items-center gap-1.5 px-3 py-1.5 bg-muted rounded-full text-sm">
      <span className="text-foreground">{label}</span>
      <button
        onClick={onRemove}
        className="flex items-center justify-center w-4 h-4 rounded-full hover:bg-muted-foreground/20 transition-colors"
        aria-label={`Remove ${label} filter`}
      >
        <X className="h-3 w-3" />
      </button>
    </span>
  )
}

// =============================================
// Compact Filter Bar (for inline use)
// =============================================

interface CompactSearchFiltersProps {
  filters: SearchFilters
  onFiltersChange: (filters: SearchFilters) => void
  services?: string[]
  className?: string
}

export function CompactSearchFilters({
  filters,
  onFiltersChange,
  services = [],
  className,
}: CompactSearchFiltersProps) {
  const activeFilterCount = Object.values(filters).filter(
    (v) => v !== undefined && v !== ""
  ).length
  
  return (
    <div className={cn("flex items-center gap-2", className)}>
      {/* Quick service filter */}
      {services.length > 0 && (
        <Select
          value={filters.service || ""}
          onValueChange={(value) =>
            onFiltersChange({
              ...filters,
              service: value || undefined,
            })
          }
        >
          <SelectTrigger placeholder="Service">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">All services</SelectItem>
            {services.map((service) => (
              <SelectItem key={service} value={service}>
                {service}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      )}
      
      {/* Quick status filter */}
      <Select
        value={filters.status || ""}
        onValueChange={(value) =>
          onFiltersChange({
            ...filters,
            status: (value as IncidentStatus) || undefined,
          })
        }
      >
        <SelectTrigger placeholder="Status">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="">All statuses</SelectItem>
          {STATUS_OPTIONS.map((opt) => (
            <SelectItem key={opt.value} value={opt.value}>
              {opt.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      
      {/* Clear button if filters active */}
      {activeFilterCount > 0 && (
        <Button
          variant="ghost"
          size="sm"
          onClick={() => onFiltersChange({})}
          className="text-muted-foreground"
        >
          <X className="h-4 w-4 mr-1" />
          Clear
        </Button>
      )}
    </div>
  )
}