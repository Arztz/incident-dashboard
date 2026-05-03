"use client"

import { useState, useMemo } from "react"
import { useRouter } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { EmptyState } from "@/components/ui/empty-state"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Pagination } from "@/components/ui/pagination"
import { SkillCard } from "@/components/skills/skill-card"
import { useSkills } from "@/hooks/useSkills"
import {
  Plus,
  Search,
  BookOpen,
  TrendingUp,
  Users,
  Award,
  Clock,
  LayoutGrid,
  List,
  X,
  AlertCircle,
  SearchX,
} from "lucide-react"
import type { SkillCategory } from "@/types/skill"

type ViewMode = "grid" | "list"

// Category configuration
const categoryConfig: Record<SkillCategory, { label: string; color: string }> = {
  infrastructure: { label: "Infrastructure", color: "bg-info-bg text-info" },
  database: { label: "Database", color: "bg-severity-high-bg text-severity-high" },
  frontend: { label: "Frontend", color: "bg-accent-bg text-accent" },
  backend: { label: "Backend", color: "bg-priority-urgent-bg text-priority-urgent" },
  serverless: { label: "Serverless", color: "bg-status-resolved-bg text-status-resolved" },
  security: { label: "Security", color: "bg-severity-critical-bg text-severity-critical" },
  networking: { label: "Networking", color: "bg-warning-bg text-warning" },
}

// Stats configuration
const statsCards = [
  { key: "total", label: "Total Skills", icon: BookOpen },
  { key: "users", label: "Team Members", icon: Users },
  { key: "experts", label: "Expert Level", icon: Award },
  { key: "response", label: "Avg Response", icon: Clock },
]

export default function SkillsPage() {
  const router = useRouter()
  const [searchQuery, setSearchQuery] = useState("")
  const [categoryFilter, setCategoryFilter] = useState<string>("all")
  const [viewMode, setViewMode] = useState<ViewMode>("grid")
  const [page, setPage] = useState(1)
  const pageSize = 12

  // Build filters
  const filters = useMemo(
    () => ({
      search: searchQuery || undefined,
      category: categoryFilter !== "all" ? ([categoryFilter] as SkillCategory[]) : undefined,
    }),
    [searchQuery, categoryFilter]
  )

  // Fetch skills
  const { data, isLoading, error } = useSkills(filters, page, pageSize)

  // Calculate stats from data
  const stats = useMemo(
    () => ({
      total: data?.total ?? 0,
      users: 47,
      experts: 12,
      response: "14m",
    }),
    [data]
  )

  // Active filters count
  const activeFiltersCount = [
    searchQuery ? 1 : 0,
    categoryFilter !== "all" ? 1 : 0,
  ].reduce((a, b) => a + b, 0)

  const clearFilters = () => {
    setSearchQuery("")
    setCategoryFilter("all")
  }

  // Handle skill click
  const handleSkillClick = (skillId: string) => {
    router.push(`/skills/${skillId}`)
  }

  // Handle add skill
  const handleAddSkill = () => {
    router.push("/skills/new")
  }

  // Loading skeleton
  if (isLoading) {
    return (
      <div className="p-6 lg:p-8">
        {/* Page Header */}
        <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 mb-8">
          <div>
            <Skeleton className="h-9 w-32 mb-2" />
            <Skeleton className="h-5 w-64" />
          </div>
          <div className="flex gap-3">
            <Skeleton className="h-10 w-28" />
            <Skeleton className="h-10 w-28" />
          </div>
        </div>

        {/* Stats Cards */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
          {statsCards.map(({ key, label, icon: Icon }) => (
            <Card key={key}>
              <CardContent className="pt-6">
                <div className="flex flex-row items-center justify-between pb-2">
                  <div>
                    <p className="text-sm font-medium text-foreground-secondary">
                      {label}
                    </p>
                    <div className="text-2xl font-bold mt-1">
                      <Skeleton className="h-8 w-12" />
                    </div>
                  </div>
                  <Icon className="h-5 w-5 text-foreground-muted" />
                </div>
              </CardContent>
            </Card>
          ))}
        </div>

        {/* Filters Skeleton */}
        <Card className="mb-6">
          <CardContent className="pt-6">
            <div className="flex flex-col lg:flex-row gap-4">
              <Skeleton className="h-10 flex-1" />
              <Skeleton className="h-10 w-48" />
              <Skeleton className="h-10 w-24" />
            </div>
          </CardContent>
        </Card>

        {/* Skills Grid Skeleton */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {[...Array(6)].map((_, i) => (
            <Card key={i}>
              <CardContent className="pt-6">
                <div className="space-y-3">
                  <Skeleton className="h-5 w-3/4" />
                  <Skeleton className="h-4 w-1/2" />
                  <div className="flex gap-2">
                    <Skeleton className="h-6 w-16" />
                    <Skeleton className="h-6 w-20" />
                  </div>
                  <Skeleton className="h-16 w-full" />
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      </div>
    )
  }

  // Error state
  if (error) {
    return (
      <div className="p-6 lg:p-8">
        <EmptyState
          icon={AlertCircle}
          title="Failed to load skills"
          description="We couldn't retrieve the skills list. Please try again."
          actionButton={{
            label: "Try Again",
            onClick: () => window.location.reload(),
            variant: "secondary",
          }}
        />
      </div>
    )
  }

  // Empty state - no skills at all
  if (!data || data.skills.length === 0 && !activeFiltersCount) {
    return (
      <div className="p-6 lg:p-8">
        {/* Page Header */}
        <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 mb-8">
          <div>
            <h1 className="text-3xl font-bold text-foreground">Skills</h1>
            <p className="text-foreground-secondary mt-1">
              Manage team expertise and skill-based routing
            </p>
          </div>
          <div className="flex gap-3">
            <Button variant="secondary" className="gap-2" onClick={() => router.push("/skills/analytics")}>
              <TrendingUp className="h-4 w-4" />
              Analytics
            </Button>
            <Button className="gap-2" onClick={handleAddSkill}>
              <Plus className="h-4 w-4" />
              Add Skill
            </Button>
          </div>
        </div>

        <EmptyState
          icon={BookOpen}
          title="No skills yet"
          description="Build your team's knowledge base by adding skills and expertise areas."
          actionButton={{
            label: "Create First Skill",
            onClick: handleAddSkill,
          }}
        />
      </div>
    )
  }

  // No results after filtering
  if (data.skills.length === 0 && activeFiltersCount > 0) {
    return (
      <div className="p-6 lg:p-8">
        {/* Page Header */}
        <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 mb-8">
          <div>
            <h1 className="text-3xl font-bold text-foreground">Skills</h1>
            <p className="text-foreground-secondary mt-1">
              Manage team expertise and skill-based routing
            </p>
          </div>
          <div className="flex gap-3">
            <Button variant="secondary" className="gap-2" onClick={() => router.push("/skills/analytics")}>
              <TrendingUp className="h-4 w-4" />
              Analytics
            </Button>
            <Button className="gap-2" onClick={handleAddSkill}>
              <Plus className="h-4 w-4" />
              Add Skill
            </Button>
          </div>
        </div>

        <EmptyState
          icon={SearchX}
          title="No results found"
          description="No skills match your current filters. Try adjusting your search criteria."
          actionButton={{
            label: "Clear All Filters",
            onClick: clearFilters,
            variant: "secondary",
          }}
        />
      </div>
    )
  }

  // Normal state with data
  return (
    <div className="p-6 lg:p-8">
      {/* Page Header */}
      <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 mb-8">
        <div>
          <h1 className="text-3xl font-bold text-foreground">Skills</h1>
          <p className="text-foreground-secondary mt-1">
            Manage team expertise and skill-based routing
          </p>
        </div>
        <div className="flex gap-3">
          <Button
            variant="secondary"
            className="gap-2"
            onClick={() => router.push("/skills/analytics")}
          >
            <TrendingUp className="h-4 w-4" />
            Analytics
          </Button>
          <Button className="gap-2" onClick={handleAddSkill}>
            <Plus className="h-4 w-4" />
            Add Skill
          </Button>
        </div>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
        {statsCards.map(({ key, label, icon: Icon }) => (
          <Card key={key}>
            <CardContent className="pt-6">
              <div className="flex flex-row items-center justify-between pb-2">
                <CardContent className="p-0">
                  <p className="text-sm font-medium text-foreground-secondary">
                    {label}
                  </p>
                  <div className="text-2xl font-bold mt-1">
                    {stats[key as keyof typeof stats]}
                  </div>
                  {key === "total" && (
                    <p className="text-xs text-foreground-muted mt-1">
                      Across all categories
                    </p>
                  )}
                </CardContent>
                <Icon className="h-5 w-5 text-foreground-muted" />
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      {/* Filters */}
      <Card className="mb-6">
        <CardContent className="pt-6">
          <div className="flex flex-col lg:flex-row gap-4">
            {/* Search */}
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-foreground-muted" />
              <Input
                placeholder="Search skills by name, description, or tags..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="pl-10 pr-10"
              />
              {searchQuery && (
                <button
                  onClick={() => setSearchQuery("")}
                  className="absolute right-3 top-1/2 -translate-y-1/2 text-foreground-muted hover:text-foreground"
                >
                  <X className="h-4 w-4" />
                </button>
              )}
            </div>

            {/* Category Filter */}
            <Select value={categoryFilter} onValueChange={setCategoryFilter}>
              <SelectTrigger className="w-full lg:w-48">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All Categories</SelectItem>
                <SelectItem value="infrastructure">Infrastructure</SelectItem>
                <SelectItem value="database">Database</SelectItem>
                <SelectItem value="frontend">Frontend</SelectItem>
                <SelectItem value="backend">Backend</SelectItem>
                <SelectItem value="serverless">Serverless</SelectItem>
                <SelectItem value="security">Security</SelectItem>
                <SelectItem value="networking">Networking</SelectItem>
              </SelectContent>
            </Select>

            {/* View Toggle */}
            <div className="flex items-center gap-1 border border-border rounded-md p-1">
              <button
                onClick={() => setViewMode("grid")}
                className={`p-2 rounded transition-colors ${
                  viewMode === "grid"
                    ? "bg-primary text-primary-foreground"
                    : "text-foreground-muted hover:text-foreground"
                }`}
                aria-label="Grid view"
              >
                <LayoutGrid className="h-4 w-4" />
              </button>
              <button
                onClick={() => setViewMode("list")}
                className={`p-2 rounded transition-colors ${
                  viewMode === "list"
                    ? "bg-primary text-primary-foreground"
                    : "text-foreground-muted hover:text-foreground"
                }`}
                aria-label="List view"
              >
                <List className="h-4 w-4" />
              </button>
            </div>
          </div>

          {/* Active Filters */}
          {activeFiltersCount > 0 && (
            <div className="flex items-center gap-2 mt-4 pt-4 border-t border-border">
              <span className="text-sm text-foreground-muted">Active filters:</span>
              <div className="flex flex-wrap items-center gap-2">
                {searchQuery && (
                  <Badge variant="secondary" className="gap-1 pr-1">
                    Search: &ldquo;{searchQuery}&rdquo;
                    <button onClick={() => setSearchQuery("")} className="ml-1 hover:text-foreground">
                      <X className="h-3 w-3" />
                    </button>
                  </Badge>
                )}
                {categoryFilter !== "all" && (
                  <Badge variant="secondary" className="gap-1 pr-1">
                    {categoryConfig[categoryFilter as SkillCategory]?.label}
                    <button onClick={() => setCategoryFilter("all")} className="ml-1 hover:text-foreground">
                      <X className="h-3 w-3" />
                    </button>
                  </Badge>
                )}
                <button onClick={clearFilters} className="text-sm text-primary hover:underline">
                  Clear all
                </button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Skills Grid */}
      <div
        className={`grid gap-4 ${
          viewMode === "grid"
            ? "grid-cols-1 md:grid-cols-2 lg:grid-cols-3"
            : "grid-cols-1"
        }`}
      >
        {data?.skills.map((skill) => (
          <SkillCard key={skill.id} skill={skill} variant={viewMode} />
        ))}
      </div>

      {/* Pagination */}
      {data && data.total > pageSize && (
        <div className="mt-8">
          <Pagination
            currentPage={page}
            totalPages={Math.ceil(data.total / pageSize)}
            onPageChange={setPage}
          />
        </div>
      )}
    </div>
  )
}