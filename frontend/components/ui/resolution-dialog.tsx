"use client"

import { useState } from "react"
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogFooter,
  DialogTitle,
  DialogDescription,
} from "./dialog"
import { Button } from "./button"
import { Textarea } from "./textarea"
import { Label } from "./label"
import { CheckCircle } from "lucide-react"

export interface ResolutionDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  incidentTitle: string
  onSubmit: (resolution: string) => Promise<void>
}

const MIN_RESOLUTION_LENGTH = 20

export function ResolutionDialog({
  open,
  onOpenChange,
  incidentTitle,
  onSubmit,
}: ResolutionDialogProps) {
  const [resolution, setResolution] = useState("")
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const charCount = resolution.length
  const isValid = charCount >= MIN_RESOLUTION_LENGTH

  const handleSubmit = async () => {
    if (!isValid) {
      setError(`Resolution must be at least ${MIN_RESOLUTION_LENGTH} characters.`)
      return
    }

    setIsSubmitting(true)
    setError(null)

    try {
      await onSubmit(resolution)
      setResolution("")
      onOpenChange(false)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to resolve incident")
    } finally {
      setIsSubmitting(false)
    }
  }

  const handleCancel = () => {
    setResolution("")
    setError(null)
    onOpenChange(false)
  }

  return (
    <Dialog open={open} onOpenChange={handleCancel}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-full bg-success-bg flex items-center justify-center">
              <CheckCircle className="h-5 w-5 text-success" />
            </div>
            <div>
              <DialogTitle>Resolve Incident</DialogTitle>
              <DialogDescription className="mt-1">
                Incident: {incidentTitle}
              </DialogDescription>
            </div>
          </div>
        </DialogHeader>

        <div className="py-4">
          <div className="space-y-2">
            <Label htmlFor="resolution" className="text-base font-medium">
              Resolution Summary <span className="text-destructive">*</span>
            </Label>
            <p className="text-sm text-foreground-secondary">
              Describe how this incident was resolved. This helps your team learn and improve.
            </p>
            <Textarea
              id="resolution"
              placeholder="Describe what caused the issue and how it was resolved..."
              value={resolution}
              onChange={(e) => {
                setResolution(e.target.value)
                setError(null)
              }}
              rows={4}
              className="resize-none"
              autoFocus
            />
            <div className="flex justify-between items-center">
              <p className={`text-xs ${!isValid && charCount > 0 ? "text-destructive" : "text-foreground-muted"}`}>
                {charCount < MIN_RESOLUTION_LENGTH
                  ? `${MIN_RESOLUTION_LENGTH - charCount} more characters required`
                  : "Minimum length met"}
              </p>
              <p className="text-xs text-foreground-muted">
                {charCount} characters
              </p>
            </div>
            {error && (
              <p className="text-sm text-destructive mt-2">{error}</p>
            )}
          </div>
        </div>

        <DialogFooter>
          <Button variant="secondary" onClick={handleCancel} disabled={isSubmitting}>
            Cancel
          </Button>
          <Button onClick={handleSubmit} disabled={!isValid} isLoading={isSubmitting}>
            Resolve Incident
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}