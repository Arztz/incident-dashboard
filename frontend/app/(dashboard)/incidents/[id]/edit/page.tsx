"use client"

import { use } from "react"
import { notFound } from "next/navigation"
import { useRouter } from "next/navigation"
import { PageContainer } from "@/components/layout"
import { IncidentForm } from "@/components/incidents"
import { incidentsApi } from "@/lib/api"
import { useQuery } from "@tanstack/react-query"
import type { UpdateIncidentRequest, IncidentStatus, IncidentPriority, IncidentSeverity } from "@/types/incident"

interface EditIncidentPageProps {
  params: Promise<{ id: string }>
}

export default function EditIncidentPage({ params }: EditIncidentPageProps) {
  const resolvedParams = use(params)
  const router = useRouter()

  const { data: incident, isLoading, error } = useQuery({
    queryKey: ["incident", resolvedParams.id],
    queryFn: () => incidentsApi.get(resolvedParams.id),
  })

  const handleSubmit = async (data: {
    title: string
    description?: string
    status: IncidentStatus
    priority: IncidentPriority
    severity: IncidentSeverity
    affected_service?: string
    tags?: string[]
  }) => {
    try {
      const request: UpdateIncidentRequest = {
        title: data.title,
        description: data.description,
        status: data.status,
        priority: data.priority,
        severity: data.severity,
        affected_service: data.affected_service,
        tags: data.tags,
      }
      await incidentsApi.update(resolvedParams.id, request)
      router.push(`/incidents/${resolvedParams.id}`)
    } catch (error) {
      console.error("Failed to update incident:", error)
      throw error
    }
  }

  if (isLoading) {
    return (
      <PageContainer title="Edit Incident">
        <div className="max-w-2xl">
          <div className="h-64 bg-muted animate-pulse rounded-lg" />
        </div>
      </PageContainer>
    )
  }

  if (error || !incident) {
    notFound()
  }

  return (
    <PageContainer
      title="Edit Incident"
      description={`Editing: ${incident.title}`}
    >
      <div className="max-w-2xl">
        <IncidentForm
          initialData={{
            title: incident.title,
            description: incident.description,
            status: incident.status,
            priority: incident.priority,
            severity: incident.severity,
            affected_service: incident.affected_service,
            tags: incident.tags,
          }}
          onSubmit={handleSubmit}
        />
      </div>
    </PageContainer>
  )
}
