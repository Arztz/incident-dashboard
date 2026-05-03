import Link from "next/link"
import { formatDistanceToNow } from "date-fns"
import { Card, CardContent, CardHeader } from "@/components/ui/card"
import { StatusBadge } from "./StatusBadge"
import { PriorityBadge } from "./PriorityBadge"
import { AlertCircle } from "lucide-react"

interface IncidentCardProps {
  incident: {
    id: string
    title: string
    status: "open" | "investigating" | "resolved"
    priority: "urgent" | "normal"
    affected_service?: string
    created_at: string
  }
}

export function IncidentCard({ incident }: IncidentCardProps) {
  return (
    <Link href={`/incidents/${incident.id}`}>
      <Card className="hover:bg-accent/50 transition-colors cursor-pointer">
        <CardHeader className="pb-2">
          <div className="flex items-start justify-between gap-2">
            <div className="flex items-center gap-2 min-w-0 flex-1">
              <AlertCircle className="h-4 w-4 text-muted-foreground shrink-0" />
              <span className="font-medium line-clamp-1">{incident.title}</span>
            </div>
            <PriorityBadge priority={incident.priority} />
          </div>
        </CardHeader>
        <CardContent className="space-y-2">
          <div className="flex items-center gap-2 text-sm text-muted-foreground flex-wrap">
            <StatusBadge status={incident.status} />
            {incident.affected_service && (
              <span>• {incident.affected_service}</span>
            )}
          </div>
          <p className="text-xs text-muted-foreground">
            {formatDistanceToNow(new Date(incident.created_at), { addSuffix: true })}
          </p>
        </CardContent>
      </Card>
    </Link>
  )
}
