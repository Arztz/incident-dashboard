"use client"

import { useState } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import { PageContainer } from "@/components/layout"
import { IncidentTable } from "@/components/incidents"
import { FilterPanel } from "@/components/ui/filter-panel"
import { Pagination } from "@/components/ui/pagination"
import { Button } from "@/components/ui/button"
import { EmptyState } from "@/components/ui/empty-state"
import { Skeleton } from "@/components/ui/skeleton"
import { incidentsApi } from "@/lib/api"
import { Plus, AlertCircle, ClipboardList, SearchX } from "lucide-react"
import { useQuery } from "@tanstack/react-query"

const filterFields = [
  {
    key: "status",
    label: "Status",
    type: "select" as const,
    options: [
      { label: "Open", value: "open" },
      { label: "Investigating", value: "investigating" },
      { label: "Resolved", value: "resolved" },
    ],
  },
  {
    key: "priority",
    label: "Priority",
    type: "select" as const,
    options: [
      { label: "Urgent", value: "urgent" },
      { label: "Normal", value: "normal" },
    ],
  },
  {
    key: "severity",
    label: "Severity",
    type: "select" as const,
    options: [
      { label: "Critical", value: "critical" },
      { label: "High", value: "high" },
      { label: "Medium", value: "medium" },
      { label: "Low", value: "low" },
    ],
  },
  {
    key: "service",
    label: "Service",
    type: "text" as const,
    placeholder: "Search service...",
  },
]

export default function IncidentsPage() {
  const router = useRouter()
  const searchParams = useSearchParams()
  
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState<Record<string, string>>({
    status: searchParams.get("status") || "",
    priority: searchParams.get("priority") || "",
    severity: searchParams.get("severity") || "",
    service: searchParams.get("service") || "",
  })

  const { data, isLoading, error } = useQuery({
    queryKey: ["incidents", page, filters],
    queryFn: () => incidentsApi.list({
      page,
      pageSize: 20,
      ...filters,
    }),
  })

  const handleFilterChange = (key: string, value: string) => {
    setFilters((prev) => ({ ...prev, [key]: value }))
    setPage(1) // Reset to first page when filters change
  }

  const handleClearFilters = () => {
    setFilters({
      status: "",
      priority: "",
      severity: "",
      service: "",
    })
    setPage(1)
  }

  // Stats from response
  const stats = data?.stats || {
    total: 0,
    open: 0,
    investigating: 0,
    resolved: 0,
  }

  // Check if any filters are active
  const hasActiveFilters = Object.values(filters).some((v) => v !== "")

  // Loading state - skeleton
  if (isLoading) {
    return (
      <PageContainer
        title="Incidents"
        description="Loading..."
        actions={
          <Button onClick={() => router.push("/incidents/new")}>
            <Plus className="h-4 w-4 mr-2" />
            New Incident
          </Button>
        }
      >
        {/* Stats Skeleton */}
        <div className="grid grid-cols-4 gap-4 mb-6">
          {[...Array(4)].map((_, i) => (
            <div key={i} className="bg-card border rounded-lg p-4">
              <Skeleton className="h-4 w-20 mb-2" />
              <Skeleton className="h-8 w-12" />
            </div>
          ))}
        </div>

        {/* Filters Skeleton */}
        <div className="bg-card border rounded-lg p-4 mb-6">
          <div className="flex flex-wrap gap-4">
            <Skeleton className="h-10 w-32" />
            <Skeleton className="h-10 w-32" />
            <Skeleton className="h-10 w-32" />
            <Skeleton className="h-10 w-48" />
          </div>
        </div>

        {/* Table Skeleton */}
        <div className="bg-card border rounded-lg">
          <div className="border-b p-4">
            <Skeleton className="h-6 w-full" />
          </div>
          {[...Array(5)].map((_, i) => (
            <div key={i} className="border-b last:border-0 p-4">
              <div className="flex items-center gap-4">
                <Skeleton className="h-5 w-48" />
                <Skeleton className="h-5 w-24" />
                <Skeleton className="h-5 w-20" />
                <Skeleton className="h-5 w-32" />
              </div>
            </div>
          ))}
        </div>
      </PageContainer>
    )
  }

  // Error state
  if (error) {
    return (
      <PageContainer
        title="Incidents"
        actions={
          <Button onClick={() => router.push("/incidents/new")}>
            <Plus className="h-4 w-4 mr-2" />
            New Incident
          </Button>
        }
      >
        <EmptyState
          icon={AlertCircle}
          title="Failed to load incidents"
          description="We couldn't retrieve the incidents list. Please try again."
          actionButton={{
            label: "Try Again",
            onClick: () => window.location.reload(),
            variant: "secondary",
          }}
        />
      </PageContainer>
    )
  }

  // Empty state - no incidents at all
  if (!data || data.incidents.length === 0 && !hasActiveFilters) {
    return (
      <PageContainer
        title="Incidents"
        description="No incidents yet"
        actions={
          <Button onClick={() => router.push("/incidents/new")}>
            <Plus className="h-4 w-4 mr-2" />
            New Incident
          </Button>
        }
      >
        <EmptyState
          icon={ClipboardList}
          title="No incidents yet"
          description="When incidents occur, they'll appear here. Create your first incident to get started."
          actionButton={{
            label: "Create First Incident",
            onClick: () => router.push("/incidents/new"),
          }}
        />
      </PageContainer>
    )
  }

  // No results after filtering
  if (data.incidents.length === 0 && hasActiveFilters) {
    return (
      <PageContainer
        title="Incidents"
        description={`${stats.total} total incidents`}
        actions={
          <Button onClick={() => router.push("/incidents/new")}>
            <Plus className="h-4 w-4 mr-2" />
            New Incident
          </Button>
        }
      >
        {/* Stats */}
        <div className="grid grid-cols-4 gap-4 mb-6">
          <div className="bg-card border rounded-lg p-4">
            <p className="text-sm text-muted-foreground">Total</p>
            <p className="text-2xl font-bold">{stats.total}</p>
          </div>
          <div className="bg-card border rounded-lg p-4">
            <p className="text-sm text-muted-foreground">Open</p>
            <p className="text-2xl font-bold text-red-600">{stats.open}</p>
          </div>
          <div className="bg-card border rounded-lg p-4">
            <p className="text-sm text-muted-foreground">Investigating</p>
            <p className="text-2xl font-bold text-yellow-600">{stats.investigating}</p>
          </div>
          <div className="bg-card border rounded-lg p-4">
            <p className="text-sm text-muted-foreground">Resolved</p>
            <p className="text-2xl font-bold text-green-600">{stats.resolved}</p>
          </div>
        </div>

        {/* Filters */}
        <FilterPanel
          fields={filterFields}
          filters={filters}
          onFilterChange={handleFilterChange}
          onClearFilters={handleClearFilters}
          className="mb-6"
        />

        <EmptyState
          icon={SearchX}
          title="No results found"
          description="No incidents match your current filters. Try adjusting your search criteria."
          actionButton={{
            label: "Clear All Filters",
            onClick: handleClearFilters,
            variant: "secondary",
          }}
        />
      </PageContainer>
    )
  }

  // Normal state with data
  return (
    <PageContainer
      title="Incidents"
      description={`${stats.total} total incidents`}
      actions={
        <Button onClick={() => router.push("/incidents/new")}>
          <Plus className="h-4 w-4 mr-2" />
          New Incident
        </Button>
      }
    >
      {/* Stats */}
      <div className="grid grid-cols-4 gap-4 mb-6">
        <div className="bg-card border rounded-lg p-4">
          <p className="text-sm text-muted-foreground">Total</p>
          <p className="text-2xl font-bold">{stats.total}</p>
        </div>
        <div className="bg-card border rounded-lg p-4">
          <p className="text-sm text-muted-foreground">Open</p>
          <p className="text-2xl font-bold text-red-600">{stats.open}</p>
        </div>
        <div className="bg-card border rounded-lg p-4">
          <p className="text-sm text-muted-foreground">Investigating</p>
          <p className="text-2xl font-bold text-yellow-600">{stats.investigating}</p>
        </div>
        <div className="bg-card border rounded-lg p-4">
          <p className="text-sm text-muted-foreground">Resolved</p>
          <p className="text-2xl font-bold text-green-600">{stats.resolved}</p>
        </div>
      </div>

      {/* Filters */}
      <FilterPanel
        fields={filterFields}
        filters={filters}
        onFilterChange={handleFilterChange}
        onClearFilters={handleClearFilters}
        className="mb-6"
      />

      {/* Table */}
      <IncidentTable
        incidents={data.incidents}
        isLoading={false}
      />

      {/* Pagination */}
      {data.total_pages > 1 && (
        <div className="mt-6">
          <Pagination
            currentPage={page}
            totalPages={data.total_pages}
            onPageChange={setPage}
          />
        </div>
      )}
    </PageContainer>
  )
}