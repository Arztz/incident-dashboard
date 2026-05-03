"use client"

import * as React from "react"
import { cn } from "@/lib/utils"

interface DropdownContextValue {
  open: boolean
  setOpen: (open: boolean) => void
}

const DropdownMenuContext = React.createContext<DropdownContextValue | null>(null)

function useDropdownContext() {
  const context = React.useContext(DropdownMenuContext)
  if (!context) {
    throw new Error("Dropdown components must be used within a DropdownMenu")
  }
  return context
}

interface DropdownMenuProps {
  children: React.ReactNode
}

function DropdownMenu({ children }: DropdownMenuProps) {
  const [open, setOpen] = React.useState(false)

  return (
    <DropdownMenuContext.Provider value={{ open, setOpen }}>
      <div className="relative inline-block">{children}</div>
    </DropdownMenuContext.Provider>
  )
}

interface DropdownMenuTriggerProps {
  asChild?: boolean
  children: React.ReactNode
  className?: string
}

const DropdownMenuTrigger = React.forwardRef<
  HTMLButtonElement,
  DropdownMenuTriggerProps
>(({ asChild, children, className }, ref) => {
  const { setOpen, open } = useDropdownContext()

  const handleClick = (e: React.MouseEvent) => {
    e.stopPropagation()
    setOpen(!open)
  }

  if (asChild && React.isValidElement(children)) {
    return React.cloneElement(
      children as React.ReactElement<{ ref?: React.Ref<unknown>; onClick?: React.MouseEventHandler }>,
      {
        "data-dropdown-trigger": true,
        onClick: (e: React.MouseEvent) => {
          handleClick(e)
          const originalOnClick = (children as React.ReactElement<{ onClick?: React.MouseEventHandler }>).props.onClick
          if (typeof originalOnClick === "function") {
            originalOnClick(e)
          }
        },
      } as React.ComponentPropsWithRef<"button">
    )
  }

  return (
    <button
      ref={ref}
      data-dropdown-trigger
      type="button"
      onClick={handleClick}
      className={className}
    >
      {children}
    </button>
  )
})
DropdownMenuTrigger.displayName = "DropdownMenuTrigger"

interface DropdownMenuContentProps {
  align?: "start" | "center" | "end"
  className?: string
  children: React.ReactNode
  sideOffset?: number
}

const DropdownMenuContent = React.forwardRef<
  HTMLDivElement,
  DropdownMenuContentProps
>(({ align = "end", className, children, sideOffset = 4 }, ref) => {
  const { open, setOpen } = useDropdownContext()
  const contentRef = React.useRef<HTMLDivElement>(null)
  const [position, setPosition] = React.useState<{ top: number; left?: number; right?: number } | null>(null)

  React.useEffect(() => {
    if (open) {
      // Use setTimeout to ensure DOM has updated
      const timer = setTimeout(() => {
        const trigger = document.querySelector("[data-dropdown-trigger]") as HTMLElement
        if (trigger) {
          const rect = trigger.getBoundingClientRect()
          const top = rect.bottom + sideOffset
          
          if (align === "end") {
            setPosition({ top, right: window.innerWidth - rect.right })
          } else if (align === "start") {
            setPosition({ top, left: rect.left })
          } else {
            setPosition({ top, left: rect.left + rect.width / 2 })
          }
        }
      }, 0)
      return () => clearTimeout(timer)
    } else {
      setPosition(null)
    }
  }, [open, align, sideOffset])

  React.useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      const target = e.target as HTMLElement
      if (
        !target.closest("[data-dropdown-content]") &&
        !target.closest("[data-dropdown-trigger]")
      ) {
        setOpen(false)
      }
    }

    if (open) {
      document.addEventListener("click", handleClickOutside)
    }
    return () => document.removeEventListener("click", handleClickOutside)
  }, [open, setOpen])

  React.useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen(false)
      }
    }

    if (open) {
      document.addEventListener("keydown", handleKeyDown)
    }
    return () => document.removeEventListener("keydown", handleKeyDown)
  }, [open, setOpen])

  if (!open || !position) return null

  const positionStyle: React.CSSProperties =
    align === "center"
      ? { position: "fixed", top: position.top, left: position.left, transform: "translateX(-50%)" }
      : align === "end"
      ? { position: "fixed", top: position.top, right: position.right }
      : { position: "fixed", top: position.top, left: position.left }

  return (
    <div
      ref={(node) => {
        // Handle both refs
        if (typeof ref === "function") {
          ref(node)
        } else if (ref) {
          ref.current = node
        }
        ;(contentRef as React.MutableRefObject<HTMLDivElement | null>).current = node
      }}
      data-dropdown-content
      className={cn(
        "z-50 min-w-[8rem] overflow-hidden rounded-md border border-border bg-card shadow-md",
        "animate-in fade-in-0 zoom-in-95 data-[side=bottom]:slide-in-from-top-2",
        className
      )}
      style={positionStyle}
    >
      {children}
    </div>
  )
})
DropdownMenuContent.displayName = "DropdownMenuContent"

interface DropdownMenuItemProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  children: React.ReactNode
  className?: string
  onSelect?: () => void
  disabled?: boolean
}

const DropdownMenuItem = React.forwardRef<HTMLButtonElement, DropdownMenuItemProps>(
  ({ className, children, onSelect, disabled, ...props }, ref) => {
    const { setOpen } = useDropdownContext()

    const handleClick = () => {
      if (disabled) return
      onSelect?.()
      setOpen(false)
    }

    return (
      <button
        ref={ref}
        type="button"
        onClick={handleClick}
        disabled={disabled}
        className={cn(
          "relative flex w-full cursor-pointer select-none items-center rounded-sm px-2 py-1.5 text-sm outline-none transition-colors",
          "hover:bg-accent hover:text-accent-foreground",
          "focus:bg-accent focus:text-accent-foreground",
          "data-[disabled]:pointer-events-none data-[disabled]:opacity-50",
          disabled && "opacity-50 cursor-not-allowed",
          className
        )}
        {...props}
      >
        {children}
      </button>
    )
  }
)
DropdownMenuItem.displayName = "DropdownMenuItem"

interface DropdownMenuLabelProps {
  children: React.ReactNode
  className?: string
}

const DropdownMenuLabel = React.forwardRef<HTMLDivElement, DropdownMenuLabelProps>(
  ({ className, children }, ref) => {
    return (
      <div
        ref={ref}
        className={cn("px-2 py-1.5 text-sm font-semibold", className)}
      >
        {children}
      </div>
    )
  }
)
DropdownMenuLabel.displayName = "DropdownMenuLabel"

const DropdownMenuSeparator = React.forwardRef<
  HTMLHRElement,
  React.HTMLAttributes<HTMLHRElement>
>(({ className, ...props }, ref) => {
  return (
    <hr
      ref={ref}
      className={cn("-mx-1 my-1 h-px bg-border", className)}
      {...props}
    />
  )
})
DropdownMenuSeparator.displayName = "DropdownMenuSeparator"

export {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
}
