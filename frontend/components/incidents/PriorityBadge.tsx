import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

interface PriorityBadgeProps {
  priority: "urgent" | "normal"
  className?: string
}

export function PriorityBadge({ priority, className }: PriorityBadgeProps) {
  const priorityConfig = {
    urgent: {
      label: "Urgent",
      className: "bg-priority-urgent text-white border-0",
    },
    normal: {
      label: "Normal",
      className: "bg-priority-normal-bg text-priority-normal-text border-0",
    },
  }

  const config = priorityConfig[priority]

  return (
    <Badge className={cn(config.className, className)}>
      {config.label}
    </Badge>
  )
}
