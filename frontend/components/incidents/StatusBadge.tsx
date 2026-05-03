import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

interface StatusBadgeProps {
  status: "open" | "investigating" | "resolved"
  className?: string
}

export function StatusBadge({ status, className }: StatusBadgeProps) {
  const statusConfig = {
    open: {
      label: "Open",
      className: "bg-status-open-bg text-status-open border border-status-open-border",
    },
    investigating: {
      label: "Investigating",
      className: "bg-status-investigating-bg text-status-investigating border border-status-investigating-border",
    },
    resolved: {
      label: "Resolved",
      className: "bg-status-resolved-bg text-status-resolved border border-status-resolved-border",
    },
  }

  const config = statusConfig[status]

  return (
    <Badge className={cn(config.className, className)}>
      {config.label}
    </Badge>
  )
}
