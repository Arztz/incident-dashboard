"use client"

import { ReactNode } from "react"
import { Header } from "./Header"

interface PageContainerProps {
  children: ReactNode
  title?: string
  description?: string
  actions?: ReactNode
}

export function PageContainer({
  children,
  title,
  description,
  actions,
}: PageContainerProps) {
  return (
    <div className="flex flex-col h-full">
      <Header />
      <main className="flex-1 overflow-auto p-6">
        {(title || actions) && (
          <div className="flex items-center justify-between mb-6">
            <div>
              {title && <h1 className="text-2xl font-semibold">{title}</h1>}
              {description && (
                <p className="text-muted-foreground mt-1">{description}</p>
              )}
            </div>
            {actions && <div className="flex items-center gap-2">{actions}</div>}
          </div>
        )}
        {children}
      </main>
    </div>
  )
}
