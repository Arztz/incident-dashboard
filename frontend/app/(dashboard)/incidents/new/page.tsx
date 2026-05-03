"use client"

import { useRouter } from "next/navigation"
import { PageContainer } from "@/components/layout"
import { IncidentForm } from "@/components/incidents"
import { incidentsApi } from "@/lib/api"
import type { CreateIncidentRequest, IncidentStatus, IncidentPriority, IncidentSeverity } from "@/types/incident"

export default function NewIncidentPage() {
  const router = useRouter()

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
      const request: CreateIncidentRequest = {
        title: data.title,
        description: data.description,
        status: data.status,
        priority: data.priority,
        severity: data.severity,
        affected_service: data.affected_service,
        tags: data.tags,
      }
      const incident = await incidentsApi.create(request)
      router.push(`/incidents/${incident.id}`)
    } catch (error) {
      console.error("Failed to create incident:", error)
      throw error
    }
  }

  return (
    <PageContainer
      title="New Incident"
      description="Create a new incident report"
    >
      <div className="max-w-2xl">
        <IncidentForm onSubmit={handleSubmit} />
      </div>
    </PageContainer>
  )
}
