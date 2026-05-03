"use client"

import { use } from "react"
import { useRouter } from "next/navigation"
import { useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { CheckCircle, Edit, Trash2, AlertCircle } from "lucide-react"

import { PageContainer } from "@/components/layout"
import { IncidentDetail } from "@/components/incidents"
import { Button } from "@/components/ui/button"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { ResolutionDialog } from "@/components/ui/resolution-dialog"
import { Skeleton } from "@/components/ui/skeleton"
import { incidentsApi } from "@/lib/api"
import { useIncident } from "@/hooks/use-incidents"

interface IncidentDetailPageProps {
  params: Promise<{ id: string }>
}

export default function IncidentDetailPage({ params }: IncidentDetailPageProps) {
  const resolvedParams = use(params)
  const router = useRouter()
  const queryClient = useQueryClient()

  const { data, isLoading, error } = useIncident(resolvedParams.id)

  const [showDeleteDialog, setShowDeleteDialog] = useState(false)
  const [showResolutionDialog, setShowResolutionDialog] = useState(false)

  const deleteMutation = useMutation({
    mutationFn: () => incidentsApi.delete(resolvedParams.id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["incidents"] })
      router.push("/incidents")
    },
  })

  const resolveMutation = useMutation({
    mutationFn: (resolution: string) => {
      return incidentsApi.update(resolvedParams.id, {
        status: "resolved",
        resolution,
      }).then(result => {
        // Return void to match the expected Promise<void> type
        return result
      })
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["incidents"] })
      setShowResolutionDialog(false)
    },
  })

  if (isLoading) {
    return (
      <PageContainer title="Loading...">
        <div className="space-y-6">
          {/* Title skeleton */}
          <Skeleton className="h-8 w-1/2" />
          
          {/* Stats cards */}
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            {[...Array(4)].map((_, i) => (
              <Skeleton key={i} className="h-24 w-full" />
            ))}
          </div>
          
          {/* Description skeleton */}
          <Skeleton className="h-32 w-full" />
          
          {/* Timeline skeleton */}
          <Skeleton className="h-48 w-full" />
        </div>
      </PageContainer>
    )
  }

  if (error || !data) {
    return (
      <PageContainer title="Error">
        <div className="flex flex-col items-center justify-center py-12 text-center">
          <AlertCircle className="h-12 w-12 text-destructive mb-4" />
          <h3 className="text-lg font-semibold mb-2">Failed to load incident</h3>
          <p className="text-muted-foreground mb-4">
            {error instanceof Error ? error.message : "An error occurred"}
          </p>
          <Button variant="outline" onClick={() => window.location.reload()}>
            Try Again
          </Button>
        </div>
      </PageContainer>
    )
  }

  // Handle both response formats: { incident: {...} } or direct incident object
  const incident = (data as { incident?: typeof data }).incident || data

  return (
    <>
      <PageContainer
        title={incident.title}
        actions={
          <div className="flex gap-2">
            {incident.status !== "resolved" && (
              <Button
                variant="outline"
                onClick={() => setShowResolutionDialog(true)}
              >
                <CheckCircle className="h-4 w-4 mr-2" />
                Resolve
              </Button>
            )}
            <Button
              variant="outline"
              onClick={() => router.push(`/incidents/${incident.id}/edit`)}
            >
              <Edit className="h-4 w-4 mr-2" />
              Edit
            </Button>
            <Button
              variant="destructive"
              onClick={() => setShowDeleteDialog(true)}
            >
              <Trash2 className="h-4 w-4 mr-2" />
              Delete
            </Button>
          </div>
        }
      >
        <IncidentDetail incident={incident as any} />
      </PageContainer>

      {/* Delete Confirmation Dialog */}
      <ConfirmDialog
        open={showDeleteDialog}
        onOpenChange={setShowDeleteDialog}
        title="Delete Incident"
        description="Are you sure you want to delete this incident? This action cannot be undone."
        confirmLabel="Delete"
        destructive
        isLoading={deleteMutation.isPending}
        onConfirm={() => deleteMutation.mutate()}
      />

      {/* Resolution Required Dialog */}
      <ResolutionDialog
        open={showResolutionDialog}
        onOpenChange={setShowResolutionDialog}
        incidentTitle={incident.title}
        onSubmit={async (resolution: string) => {
          await resolveMutation.mutateAsync(resolution)
        }}
      />
    </>
  )
}