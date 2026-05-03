"use client"

import { useCallback } from "react"
import { useUIStore, type Toast as ToastInterface } from "@/lib/store"

export type ToastType = "success" | "error" | "warning" | "info"

// Hook for managing toasts
export function useToast() {
  const addToast = useUIStore((state) => state.addToast)
  const removeToast = useUIStore((state) => state.removeToast)

  const toast = useCallback(
    ({ type, title, message, duration = 5000 }: Omit<ToastInterface, "id">) => {
      const id = Math.random().toString(36).slice(2)
      addToast({ type, title, message, duration })

      // Auto-dismiss
      if (duration > 0) {
        setTimeout(() => {
          removeToast(id)
        }, duration)
      }

      return id
    },
    [addToast, removeToast]
  )

  const dismiss = useCallback(
    (id: string) => {
      removeToast(id)
    },
    [removeToast]
  )

  return {
    toast,
    dismiss,
    success: (message: string, title?: string) =>
      toast({ type: "success", message, title }),
    error: (message: string, title?: string) =>
      toast({ type: "error", message, title }),
    warning: (message: string, title?: string) =>
      toast({ type: "warning", message, title }),
    info: (message: string, title?: string) =>
      toast({ type: "info", message, title }),
  }
}

// Convenience hook - returns toast function directly
export function useToastMessage() {
  const toast = useToast()
  return toast
}