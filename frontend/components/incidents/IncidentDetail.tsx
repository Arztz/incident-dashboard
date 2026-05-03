import { StatusBadge } from "./StatusBadge"
import { PriorityBadge } from "./PriorityBadge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { format } from "date-fns"
import { Clock, User, MapPin } from "lucide-react"

interface IncidentDetailProps {
  incident: {
    id: string
    title: string
    description?: string
    status: "open" | "investigating" | "resolved"
    priority: "urgent" | "normal"
    severity: "critical" | "high" | "medium" | "low"
    affected_service?: string
    location?: string
    tags: string[]
    root_cause?: string
    resolution?: string
    created_by?: { name: string }
    assigned_to?: { name: string }
    created_at: string
    updated_at: string
    resolved_at?: string
  }
}

export function IncidentDetail({ incident }: IncidentDetailProps) {
  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">{incident.title}</h1>
          <p className="text-muted-foreground mt-1">
            ID: {incident.id.slice(0, 8)}
          </p>
        </div>
        <div className="flex gap-2 shrink-0">
          <StatusBadge status={incident.status} />
          <PriorityBadge priority={incident.priority} />
        </div>
      </div>

      {/* Info Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <Card>
          <CardHeader className="py-3">
            <CardTitle className="text-sm text-muted-foreground">Severity</CardTitle>
          </CardHeader>
          <CardContent className="py-0 pb-3">
            <span className="text-lg capitalize font-medium">{incident.severity}</span>
          </CardContent>
        </Card>
        
        {incident.affected_service && (
          <Card>
            <CardHeader className="py-3">
              <CardTitle className="text-sm text-muted-foreground">Service</CardTitle>
            </CardHeader>
            <CardContent className="py-0 pb-3">
              <span className="text-lg">{incident.affected_service}</span>
            </CardContent>
          </Card>
        )}

        {incident.location && (
          <Card>
            <CardHeader className="py-3">
              <CardTitle className="text-sm text-muted-foreground flex items-center gap-1">
                <MapPin className="h-4 w-4" /> Location
              </CardTitle>
            </CardHeader>
            <CardContent className="py-0 pb-3">
              <span className="text-sm">{incident.location}</span>
            </CardContent>
          </Card>
        )}

        <Card>
          <CardHeader className="py-3">
            <CardTitle className="text-sm text-muted-foreground flex items-center gap-1">
              <Clock className="h-4 w-4" /> Created
            </CardTitle>
          </CardHeader>
          <CardContent className="py-0 pb-3">
            <span className="text-lg">
              {format(new Date(incident.created_at), "MMM d, yyyy")}
            </span>
          </CardContent>
        </Card>

        {incident.resolved_at && (
          <Card>
            <CardHeader className="py-3">
              <CardTitle className="text-sm text-muted-foreground">Resolved</CardTitle>
            </CardHeader>
            <CardContent className="py-0 pb-3">
              <span className="text-lg">
                {format(new Date(incident.resolved_at), "MMM d, yyyy")}
              </span>
            </CardContent>
          </Card>
        )}

        {(incident.created_by || incident.assigned_to) && (
          <Card>
            <CardHeader className="py-3">
              <CardTitle className="text-sm text-muted-foreground flex items-center gap-1">
                <User className="h-4 w-4" /> Team
              </CardTitle>
            </CardHeader>
            <CardContent className="py-0 pb-3">
              <div className="text-sm space-y-1">
                {incident.created_by && <div>Created: {incident.created_by.name}</div>}
                {incident.assigned_to && <div>Assigned: {incident.assigned_to.name}</div>}
              </div>
            </CardContent>
          </Card>
        )}
      </div>

      {/* Description */}
      {incident.description && (
        <Card>
          <CardHeader>
            <CardTitle>Description</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="whitespace-pre-wrap text-foreground-secondary">{incident.description}</p>
          </CardContent>
        </Card>
      )}

      {/* Root Cause */}
      {incident.root_cause && (
        <Card>
          <CardHeader>
            <CardTitle>Root Cause</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="whitespace-pre-wrap text-foreground-secondary">{incident.root_cause}</p>
          </CardContent>
        </Card>
      )}

      {/* Resolution */}
      {incident.resolution && (
        <Card>
          <CardHeader>
            <CardTitle>Resolution</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="whitespace-pre-wrap text-foreground-secondary">{incident.resolution}</p>
          </CardContent>
        </Card>
      )}

      {/* Tags */}
      {incident.tags.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {incident.tags.map((tag) => (
            <span
              key={tag}
              className="px-2 py-1 bg-accent text-accent-text rounded-md text-sm"
            >
              {tag}
            </span>
          ))}
        </div>
      )}
    </div>
  )
}
