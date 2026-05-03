"use client"

import React from "react"
import { Button } from "./button"
import { AlertTriangle, RefreshCw } from "lucide-react"

interface ErrorBoundaryFallbackProps {
  error?: Error
  resetError?: () => void
  title?: string
  description?: string
}

export function ErrorBoundaryFallback({
  error,
  resetError,
  title = "Something went wrong",
  description = "We encountered an unexpected error. Please try again.",
}: ErrorBoundaryFallbackProps) {
  return (
    <div className="flex flex-col items-center justify-center min-h-[400px] p-8 text-center">
      {/* Icon */}
      <div className="w-16 h-16 rounded-full bg-error-bg flex items-center justify-center mb-6">
        <AlertTriangle className="h-8 w-8 text-error" />
      </div>

      {/* Title */}
      <h2 className="text-xl font-semibold text-foreground mb-2">{title}</h2>

      {/* Description */}
      <p className="text-foreground-secondary max-w-md mb-6">
        {error?.message || description}
      </p>

      {/* Actions */}
      <div className="flex items-center gap-3">
        {resetError && (
          <Button onClick={resetError} className="gap-2">
            <RefreshCw className="h-4 w-4" />
            Try Again
          </Button>
        )}
        <Button variant="secondary" onClick={() => window.location.href = "/"}>
          Go to Dashboard
        </Button>
      </div>

      {/* Error ID for debugging (in development) */}
      {process.env.NODE_ENV === "development" && error?.stack && (
        <details className="mt-8 text-left w-full max-w-2xl">
          <summary className="cursor-pointer text-sm text-foreground-muted hover:text-foreground">
            Error Details (Development Only)
          </summary>
          <pre className="mt-2 p-4 bg-muted rounded-lg text-xs overflow-auto max-h-64">
            {error.stack}
          </pre>
        </details>
      )}
    </div>
  )
}

// Wrapper component for use in component trees
interface ErrorFallbackWrapperProps {
  children: React.ReactNode
  fallback?: React.ReactNode
}

export function ErrorFallbackWrapper({
  children,
  fallback,
}: ErrorFallbackWrapperProps) {
  const [hasError, setHasError] = React.useState(false)

  React.useEffect(() => {
    const handleError = () => {
      setHasError(true)
    }

    // This is a simple approach - for production, use a proper error boundary
    return () => {
      setHasError(false)
    }
  }, [])

  if (hasError) {
    return fallback || <ErrorBoundaryFallback />
  }

  return <>{children}</>
}