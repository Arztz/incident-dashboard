'use client';

import * as React from 'react';
import Link from 'next/link';
import { cn } from '@/lib/utils';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { BookOpen, TrendingUp, Users, Clock, MoreHorizontal } from 'lucide-react';
import type { Skill, SkillCategory, SkillLevel } from '@/types/skill';

export interface SkillCardProps {
  skill: Skill;
  variant?: 'grid' | 'list';
  className?: string;
}

/**
 * Category configuration with colors and labels
 */
export const categoryConfig: Record<SkillCategory, { label: string; color: string }> = {
  infrastructure: { label: 'Infrastructure', color: 'bg-info-bg text-info' },
  database: { label: 'Database', color: 'bg-severity-high-bg text-severity-high' },
  frontend: { label: 'Frontend', color: 'bg-accent-bg text-accent' },
  backend: { label: 'Backend', color: 'bg-priority-urgent-bg text-priority-urgent' },
  serverless: { label: 'Serverless', color: 'bg-status-resolved-bg text-status-resolved' },
  security: { label: 'Security', color: 'bg-severity-critical-bg text-severity-critical' },
  networking: { label: 'Networking', color: 'bg-warning-bg text-warning' },
};

/**
 * Level configuration with colors
 */
export const levelConfig: Record<SkillLevel, { label: string; color: string }> = {
  expert: { label: 'Expert', color: 'text-severity-critical font-semibold' },
  advanced: { label: 'Advanced', color: 'text-severity-high font-medium' },
  intermediate: { label: 'Intermediate', color: 'text-severity-medium' },
  beginner: { label: 'Beginner', color: 'text-severity-low' },
};

/**
 * Format date string to relative time
 */
function formatRelativeDate(dateStr: string): string {
  const date = new Date(dateStr);
  const now = new Date();
  const diffMs = now.getTime() - date.getTime();
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24));

  if (diffDays === 0) return 'Today';
  if (diffDays === 1) return 'Yesterday';
  if (diffDays < 7) return `${diffDays} days ago`;
  if (diffDays < 30) return `${Math.floor(diffDays / 7)} weeks ago`;
  if (diffDays < 365) return `${Math.floor(diffDays / 30)} months ago`;
  return `${Math.floor(diffDays / 365)} years ago`;
}

/**
 * Get initials from name
 */
function getInitials(name: string): string {
  return name
    .split(' ')
    .map(part => part[0])
    .join('')
    .toUpperCase()
    .slice(0, 2);
}

/**
 * SkillCard displays a skill in either grid or list view
 */
export function SkillCard({ skill, variant = 'grid', className }: SkillCardProps) {
  const [showActions, setShowActions] = React.useState(false);

  const categoryStyle = categoryConfig[skill.category];
  const levelStyle = levelConfig[skill.level];

  // Grid variant
  if (variant === 'grid') {
    return (
      <Link href={`/skills/${skill.id}`} className="block">
        <Card
          className={cn(
            'h-full hover:shadow-card-hover transition-all duration-200 cursor-pointer',
            'border-border hover:border-border-hover',
            className
          )}
        >
          <CardHeader className="pb-3">
            <div className="flex items-start justify-between gap-3">
              <div className="flex items-center gap-3 min-w-0">
                <div className="w-10 h-10 bg-background-secondary rounded-lg flex items-center justify-center flex-shrink-0">
                  <BookOpen className="h-5 w-5 text-foreground-secondary" />
                </div>
                <div className="min-w-0">
                  <h3 className="font-semibold text-foreground truncate">
                    {skill.name}
                  </h3>
                  <Badge
                    variant="secondary"
                    className={cn('mt-1 text-xs', categoryStyle.color)}
                  >
                    {categoryStyle.label}
                  </Badge>
                </div>
              </div>
            </div>
          </CardHeader>

          <CardContent>
            {/* Description */}
            {skill.description && (
              <p className="text-sm text-foreground-secondary line-clamp-2 mb-4">
                {skill.description}
              </p>
            )}

            {/* Stats */}
            <div className="grid grid-cols-3 gap-2 mb-4">
              <div>
                <p className="text-xs text-foreground-muted">Level</p>
                <p className={cn('text-sm', levelStyle.color)}>
                  {levelStyle.label}
                </p>
              </div>
              <div>
                <p className="text-xs text-foreground-muted">Users</p>
                <p className="text-sm font-medium">
                  {skill.certifiedUsers ?? 0}
                </p>
              </div>
              <div>
                <p className="text-xs text-foreground-muted">Response</p>
                <p className="text-sm font-medium">
                  {skill.avgResponseTime ?? '-'}
                </p>
              </div>
            </div>

            {/* Footer */}
            <div className="flex items-center justify-between pt-3 border-t border-border">
              <div className="flex items-center gap-2 text-xs text-foreground-secondary">
                <TrendingUp className="h-3.5 w-3.5" />
                <span>{skill.incidentsHandled ?? 0} incidents</span>
              </div>
              {skill.author && (
                <div className="flex items-center gap-1.5">
                  <Avatar className="h-5 w-5">
                    <AvatarFallback className="text-[10px]">
                      {getInitials(skill.author.name)}
                    </AvatarFallback>
                  </Avatar>
                  <span className="text-xs text-foreground-muted">
                    {skill.author.name.split(' ')[0]}
                  </span>
                </div>
              )}
            </div>
          </CardContent>
        </Card>
      </Link>
    );
  }

  // List variant
  return (
    <Link href={`/skills/${skill.id}`} className="block">
      <Card
        className={cn(
          'hover:shadow-card-hover transition-all duration-200 cursor-pointer',
          'border-border hover:border-border-hover',
          className
        )}
        onMouseEnter={() => setShowActions(true)}
        onMouseLeave={() => setShowActions(false)}
      >
        <CardContent className="py-4 px-5">
          <div className="flex items-center gap-4">
            {/* Icon */}
            <div className="w-10 h-10 bg-background-secondary rounded-lg flex items-center justify-center flex-shrink-0">
              <BookOpen className="h-5 w-5 text-foreground-secondary" />
            </div>

            {/* Main content */}
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-2 mb-1">
                <h3 className="font-medium text-foreground truncate">
                  {skill.name}
                </h3>
                <Badge
                  variant="secondary"
                  className={cn('text-xs', categoryStyle.color)}
                >
                  {categoryStyle.label}
                </Badge>
                <Badge
                  variant="secondary"
                  className={cn('text-xs', levelStyle.color)}
                >
                  {levelStyle.label}
                </Badge>
              </div>
              {skill.description && (
                <p className="text-sm text-foreground-secondary truncate">
                  {skill.description}
                </p>
              )}
            </div>

            {/* Stats */}
            <div className="hidden md:flex items-center gap-6">
              <div className="text-center">
                <div className="flex items-center gap-1 text-foreground-muted">
                  <Users className="h-3.5 w-3.5" />
                  <span className="text-xs">Users</span>
                </div>
                <p className="text-sm font-medium">{skill.certifiedUsers ?? 0}</p>
              </div>
              <div className="text-center">
                <div className="flex items-center gap-1 text-foreground-muted">
                  <Clock className="h-3.5 w-3.5" />
                  <span className="text-xs">Response</span>
                </div>
                <p className="text-sm font-medium">{skill.avgResponseTime ?? '-'}</p>
              </div>
              <div className="text-center">
                <div className="flex items-center gap-1 text-foreground-muted">
                  <TrendingUp className="h-3.5 w-3.5" />
                  <span className="text-xs">Incidents</span>
                </div>
                <p className="text-sm font-medium">{skill.incidentsHandled ?? 0}</p>
              </div>
            </div>

            {/* Author */}
            {skill.author && (
              <div className="hidden lg:flex items-center gap-2 min-w-[120px]">
                <Avatar className="h-6 w-6">
                  <AvatarFallback className="text-xs">
                    {getInitials(skill.author.name)}
                  </AvatarFallback>
                </Avatar>
                <div>
                  <p className="text-xs text-foreground-muted">Author</p>
                  <p className="text-sm">{skill.author.name.split(' ')[0]}</p>
                </div>
              </div>
            )}

            {/* Actions */}
            <div className={cn('transition-opacity', showActions ? 'opacity-100' : 'opacity-0')}>
              <Button variant="ghost" size="icon" className="h-8 w-8">
                <MoreHorizontal className="h-4 w-4" />
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>
    </Link>
  );
}
