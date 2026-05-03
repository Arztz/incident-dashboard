"use client"

import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Button } from "@/components/ui/button"
import { X } from "lucide-react"

export interface FilterField {
  key: string
  label: string
  type: "select" | "text"
  options?: { label: string; value: string }[]
  placeholder?: string
}

interface FilterPanelProps {
  fields: FilterField[]
  filters: Record<string, string>
  onFilterChange: (key: string, value: string) => void
  onClearFilters: () => void
  className?: string
}

export function FilterPanel({
  fields,
  filters,
  onFilterChange,
  onClearFilters,
  className,
}: FilterPanelProps) {
  const hasActiveFilters = Object.values(filters).some((v) => v !== "")

  return (
    <div className={`bg-card border rounded-lg p-4 ${className || ""}`}>
      <div className="flex flex-wrap items-end gap-4">
        {fields.map((field) => (
          <div key={field.key} className="flex-1 min-w-[160px]">
            <label className="text-sm font-medium text-muted-foreground mb-1.5 block">
              {field.label}
            </label>
            {field.type === "select" ? (
              <Select
                value={filters[field.key] || ""}
                onValueChange={(value) => onFilterChange(field.key, value)}
              >
                <SelectTrigger placeholder={field.placeholder || `Select ${field.label}...`}>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All</SelectItem>
                  {field.options?.map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                      {option.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            ) : (
              <Input
                type="text"
                placeholder={field.placeholder || `Search ${field.label}...`}
                value={filters[field.key] || ""}
                onChange={(e) => onFilterChange(field.key, e.target.value)}
              />
            )}
          </div>
        ))}

        {hasActiveFilters && (
          <Button
            variant="ghost"
            size="sm"
            onClick={onClearFilters}
            className="text-muted-foreground hover:text-foreground"
          >
            <X className="h-4 w-4 mr-1" />
            Clear
          </Button>
        )}
      </div>
    </div>
  )
}