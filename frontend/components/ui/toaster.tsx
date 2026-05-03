"use client"

import { useEffect, useState } from "react"
import { useUIStore, type Toast as ToastType } from "@/lib/store"
import { cn } from "@/lib/utils"
import { X, CheckCircle, XCircle, AlertTriangle, Info } from "lucide-react"

const toastIcons = {
  success: <CheckCircle className="h-5 w-5 text-success" />,
  error: <XCircle className="h-5 w-5 text-error" />,
  warning: <AlertTriangle className="h-5 w-5 text-warning" />,
  info: <Info className="h-5 w-5 text-info" />,
}

const toastStyles = {
  success: "border-l-4 border-l-success",
  error: "border-l-4 border-l-error",
  warning: "border-l-4 border-l-warning",
  info: "border-l-4 border-l-info",
}

export function Toaster() {
  const { toasts, removeToast } = useUIStore()
  const [mounted, setMounted] = useState(false)

  useEffect(() => {
    setMounted(true)
  }, [])

  if (!mounted) return null

  return (
    <div
      className="fixed top-4 right-4 z-[100] flex flex-col gap-2 w-full max-w-sm"
      aria-live="polite"
      aria-label="Notifications"
    >
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className={cn(
            "bg-card border border-border rounded-lg shadow-lg p-4",
            "flex items-start gap-3",
            "animate-in slide-in-from-right fade-in duration-300",
            toastStyles[toast.type]
          )}
          role={toast.type === "error" ? "alert" : "status"}
        >
          {/* Icon */}
          <div className="flex-shrink-0 mt-0.5">
            {toastIcons[toast.type]}
          </div>

          {/* Content */}
          <div className="flex-1 min-w-0">
            {toast.title && (
              <p className="font-medium text-foreground">{toast.title}</p>
            )}
            <p className={cn("text-sm text-foreground-secondary", toast.title && "mt-1")}>
              {toast.message}
            </p>
          </div>

          {/* Close button */}
          <button
            onClick={() => removeToast(toast.id)}
            className="flex-shrink-0 text-foreground-muted hover:text-foreground transition-colors"
            aria-label="Dismiss notification"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
      ))}
    </div>
  )
}

// Simple toast function for programmatic use
export function toast(options: { type: "success" | "error" | "warning" | "info"; title?: string; message: string; duration?: number }) {
  const store = useUIStore.getState()
  const id = Math.random().toString(36).slice(2)
  
  store.addToast({
    type: options.type,
    title: options.title,
    message: options.message,
    duration: options.duration ?? 5000,
  })

  if (options.duration !== 0) {
    setTimeout(() => {
      store.removeToast(id)
    }, options.duration ?? 5000)
  }

  return id
}