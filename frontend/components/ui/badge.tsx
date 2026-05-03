import * as React from 'react';
import { cn } from '@/lib/utils';

export interface BadgeProps extends React.HTMLAttributes<HTMLSpanElement> {
  variant?: 'default' | 'secondary' | 'status' | 'severity' | 'priority';
  status?: 'open' | 'investigating' | 'resolved';
  severity?: 'critical' | 'high' | 'medium' | 'low';
}

const Badge = React.forwardRef<HTMLSpanElement, BadgeProps>(
  ({ className, variant = 'default', status, severity, ...props }, ref) => {
    const getStatusStyles = () => {
      if (!status) return '';
      switch (status) {
        case 'open':
          return 'bg-status-open-bg text-status-open border border-status-open-border';
        case 'investigating':
          return 'bg-status-investigating-bg text-status-investigating border border-status-investigating-border';
        case 'resolved':
          return 'bg-status-resolved-bg text-status-resolved border border-status-resolved-border';
      }
    };

    const getSeverityStyles = () => {
      if (!severity) return '';
      switch (severity) {
        case 'critical':
          return 'bg-severity-critical-bg text-severity-critical border border-severity-critical-border';
        case 'high':
          return 'bg-severity-high-bg text-severity-high border border-severity-high-border';
        case 'medium':
          return 'bg-severity-medium-bg text-severity-medium border border-severity-medium-border';
        case 'low':
          return 'bg-severity-low-bg text-severity-low border border-severity-low-border';
      }
    };

    const getVariantStyles = () => {
      switch (variant) {
        case 'status':
          return getStatusStyles();
        case 'severity':
          return getSeverityStyles();
        case 'secondary':
          return 'bg-secondary text-secondary-foreground';
        default:
          return 'bg-primary text-primary-foreground';
      }
    };

    return (
      <span
        ref={ref}
        className={cn(
          'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold uppercase tracking-wide transition-colors',
          getVariantStyles(),
          className
        )}
        {...props}
      />
    );
  }
);
Badge.displayName = 'Badge';

export { Badge };