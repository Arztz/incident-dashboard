import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { StatusBadge } from './StatusBadge'

describe('StatusBadge', () => {
  it('renders open status correctly', () => {
    render(<StatusBadge status="open" />)
    expect(screen.getByText('Open')).toBeInTheDocument()
  })

  it('renders investigating status correctly', () => {
    render(<StatusBadge status="investigating" />)
    expect(screen.getByText('Investigating')).toBeInTheDocument()
  })

  it('renders resolved status correctly', () => {
    render(<StatusBadge status="resolved" />)
    expect(screen.getByText('Resolved')).toBeInTheDocument()
  })

  it('applies custom className', () => {
    const { container } = render(<StatusBadge status="open" className="custom-class" />)
    expect(container.firstChild).toHaveClass('custom-class')
  })
})