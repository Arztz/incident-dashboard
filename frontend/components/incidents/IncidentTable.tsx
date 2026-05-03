"use client"

import Link from "next/link"
import { formatDistanceToNow } from "date-fns"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { StatusBadge } from "./StatusBadge"
import { PriorityBadge } from "./PriorityBadge"
import type { Incident } from "@/types/incident"

interface IncidentTableProps {
  incidents: Incident[]
  isLoading?: boolean
}

export function IncidentTable({ incidents, isLoading }: IncidentTableProps) {
  if (isLoading) {
    return (
      <div className="space-y-4">
        {[...Array(5)].map((_, i) => (
          <div key={i} className="h-12 bg-muted animate-pulse rounded-md" />
        ))}
      </div>
    )
  }

  if (incidents.length === 0) {
    return (
      <div className="text-center py-12 text-muted-foreground">
        No incidents found
      </div>
    )
  }

  return (
    <div className="border rounded-lg">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Title</TableHead>
            <TableHead>Status</TableHead>
            <TableHead>Priority</TableHead>
            <TableHead>Service</TableHead>
            <TableHead>Created</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {incidents.map((incident) => (
            <TableRow key={incident.id}>
              <TableCell>
                <Link
                  href={`/incidents/${incident.id}`}
                  className="font-medium hover:underline"
                >
                  {incident.title}
                </Link>
                {(incident.tags ?? []).length > 0 && (
                  <div className="flex flex-wrap gap-1 mt-1">
                    {(incident.tags ?? []).slice(0, 3).map((tag) => (
                      <span
                        key={tag}
                        className="text-xs bg-accent px-1.5 py-0.5 rounded"
                      >
                        {tag}
                      </span>
                    ))}
                    {(incident.tags ?? []).length > 3 && (
                      <span className="text-xs text-muted-foreground">
                        +{(incident.tags ?? []).length - 3}
                      </span>
                    )}
                  </div>
                )}
              </TableCell>
              <TableCell>
                <StatusBadge status={incident.status} />
              </TableCell>
              <TableCell>
                <PriorityBadge priority={incident.priority} />
              </TableCell>
              <TableCell className="text-muted-foreground">
                {incident.affected_service || "—"}
              </TableCell>
              <TableCell className="text-muted-foreground">
                {formatDistanceToNow(new Date(incident.created_at), { addSuffix: true })}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
