'use client';

import * as React from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { cn } from '@/lib/utils';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog';
import { 
  BookOpen, 
  Calendar, 
  User as UserIcon, 
  Pencil, 
  Trash2, 
  Link as LinkIcon,
  TrendingUp,
  Users,
  Clock,
  ArrowLeft,
  AlertTriangle,
} from 'lucide-react';
import type { Skill, SkillCategory, SkillLevel } from '@/types/skill';
import { categoryConfig, levelConfig } from './skill-card';

export interface SkillDetailProps {
  skill: Skill;
  onEdit?: (skill: Skill) => void;
  onDelete?: (skill: Skill) => void;
  onLinkIncident?: (skill: Skill) => void;
  className?: string;
}

/**
 * Simple markdown renderer for skill content
 */
function MarkdownContent({ content }: { content: string }) {
  const renderMarkdown = (text: string) => {
    const lines = text.split('\n');
    const elements: React.ReactNode[] = [];
    let inCodeBlock = false;
    let codeContent: string[] = [];
    let inList = false;
    let listItems: string[] = [];
    let listType: 'ul' | 'ol' = 'ul';

    const flushList = () => {
      if (listItems.length > 0) {
        const ListTag = listType === 'ul' ? 'ul' : 'ol';
        elements.push(
          <ListTag key={`list-${elements.length}`} className={cn(
            listType === 'ul' ? 'list-disc pl-5 space-y-1' : 'list-decimal pl-5 space-y-1',
            'my-3'
          )}>
            {listItems.map((item, i) => (
              <li key={i}>{item}</li>
            ))}
          </ListTag>
        );
        listItems = [];
      }
      inList = false;
    };

    lines.forEach((line, index) => {
      // Code block
      if (line.startsWith('```')) {
        if (inCodeBlock) {
          flushList();
          elements.push(
            <pre key={`code-${elements.length}`} className="bg-background-tertiary rounded-lg p-4 overflow-x-auto my-4 text-sm font-mono border border-border">
              <code>{codeContent.join('\n')}</code>
            </pre>
          );
          codeContent = [];
          inCodeBlock = false;
        } else {
          flushList();
          inCodeBlock = true;
        }
        return;
      }

      if (inCodeBlock) {
        codeContent.push(line);
        return;
      }

      // Headers
      if (line.startsWith('# ')) {
        flushList();
        elements.push(
          <h1 key={`h1-${index}`} className="text-2xl font-bold mt-8 mb-4 text-foreground">
            {line.slice(2)}
          </h1>
        );
        return;
      }
      if (line.startsWith('## ')) {
        flushList();
        elements.push(
          <h2 key={`h2-${index}`} className="text-xl font-semibold mt-6 mb-3 text-foreground">
            {line.slice(3)}
          </h2>
        );
        return;
      }
      if (line.startsWith('### ')) {
        flushList();
        elements.push(
          <h3 key={`h3-${index}`} className="text-lg font-medium mt-4 mb-2 text-foreground">
            {line.slice(4)}
          </h3>
        );
        return;
      }

      // List items
      if (line.match(/^[-*]\s/)) {
        if (!inList) {
          listType = 'ul';
          inList = true;
        } else if (listType !== 'ul') {
          flushList();
          listType = 'ul';
        }
        listItems.push(line.slice(2));
        return;
      }
      if (line.match(/^\d+\.\s/)) {
        if (!inList) {
          listType = 'ol';
          inList = true;
        } else if (listType !== 'ol') {
          flushList();
          listType = 'ol';
        }
        listItems.push(line.replace(/^\d+\.\s/, ''));
        return;
      }

      // Flush pending list on empty or non-list line
      if (inList && line.trim() !== '' && !line.match(/^[-*\d]/)) {
        flushList();
      }

      // Skip empty lines
      if (line.trim() === '') {
        return;
      }

      // Inline formatting
      let processedLine = line
        // Bold
        .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
        // Italic
        .replace(/\*(.*?)\*/g, '<em>$1</em>')
        // Inline code
        .replace(/`(.*?)`/g, '<code class="bg-background-secondary px-1.5 py-0.5 rounded text-sm font-mono text-severity-high">$1</code>')
        // Links
        .replace(/\[(.*?)\]\((.*?)\)/g, '<a href="$2" class="text-link underline hover:text-link/80" target="_blank" rel="noopener noreferrer">$1</a>');

      elements.push(
        <p
          key={`p-${index}`}
          className="text-foreground leading-relaxed"
          dangerouslySetInnerHTML={{ __html: processedLine }}
        />
      );
    });

    flushList();
    return elements;
  };

  return (
    <div className="prose prose-sm max-w-none text-foreground">
      {renderMarkdown(content)}
    </div>
  );
}

/**
 * Format date string to readable format
 */
function formatDate(dateStr: string): string {
  const date = new Date(dateStr);
  return date.toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  });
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
 * SkillDetail displays full skill information with actions
 */
export function SkillDetail({ skill, onEdit, onDelete, onLinkIncident, className }: SkillDetailProps) {
  const router = useRouter();
  const [showDeleteDialog, setShowDeleteDialog] = React.useState(false);
  const [isDeleting, setIsDeleting] = React.useState(false);

  const categoryStyle = categoryConfig[skill.category];
  const levelStyle = levelConfig[skill.level];

  const handleDelete = async () => {
    setIsDeleting(true);
    try {
      if (onDelete) {
        await onDelete(skill);
      }
      setShowDeleteDialog(false);
      router.push('/skills');
    } catch {
      setIsDeleting(false);
    }
  };

  return (
    <div className={cn('space-y-6', className)}>
      {/* Back button */}
      <Link 
        href="/skills" 
        className="inline-flex items-center gap-2 text-sm text-foreground-secondary hover:text-foreground transition-colors"
      >
        <ArrowLeft className="h-4 w-4" />
        Back to Skills
      </Link>

      {/* Main card */}
      <Card className="border-border">
        <CardHeader className="pb-4">
          <div className="flex items-start justify-between gap-4">
            <div className="flex items-start gap-4">
              <div className="w-12 h-12 bg-background-secondary rounded-lg flex items-center justify-center flex-shrink-0">
                <BookOpen className="h-6 w-6 text-foreground-secondary" />
              </div>
              <div>
                <h1 className="text-2xl font-bold text-foreground">
                  {skill.name}
                </h1>
                <div className="flex items-center gap-2 mt-2">
                  <Badge variant="secondary" className={cn(categoryStyle.color)}>
                    {categoryStyle.label}
                  </Badge>
                  <Badge variant="secondary" className={cn(levelStyle.color)}>
                    {levelStyle.label}
                  </Badge>
                </div>
              </div>
            </div>

            {/* Actions */}
            <div className="flex items-center gap-2">
              {onLinkIncident && (
                <Button 
                  variant="outline" 
                  size="sm" 
                  onClick={() => onLinkIncident(skill)}
                  className="gap-2"
                >
                  <LinkIcon className="h-4 w-4" />
                  Link to Incident
                </Button>
              )}
              {onEdit && (
                <Button 
                  variant="outline" 
                  size="sm" 
                  onClick={() => onEdit(skill)}
                  className="gap-2"
                >
                  <Pencil className="h-4 w-4" />
                  Edit
                </Button>
              )}
              <Button 
                variant="ghost" 
                size="icon" 
                onClick={() => setShowDeleteDialog(true)}
                className="text-destructive hover:text-destructive hover:bg-destructive/10"
              >
                <Trash2 className="h-4 w-4" />
              </Button>
            </div>
          </div>
        </CardHeader>

        <CardContent className="pt-0">
          {/* Description */}
          {skill.description && (
            <p className="text-foreground-secondary leading-relaxed mb-6">
              {skill.description}
            </p>
          )}

          {/* Stats */}
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 p-4 bg-background-secondary rounded-lg mb-6">
            <div className="text-center">
              <div className="flex items-center justify-center gap-1.5 text-foreground-muted mb-1">
                <Users className="h-4 w-4" />
                <span className="text-xs">Certified Users</span>
              </div>
              <p className="text-xl font-semibold text-foreground">
                {skill.certifiedUsers ?? 0}
              </p>
            </div>
            <div className="text-center">
              <div className="flex items-center justify-center gap-1.5 text-foreground-muted mb-1">
                <TrendingUp className="h-4 w-4" />
                <span className="text-xs">Incidents Handled</span>
              </div>
              <p className="text-xl font-semibold text-foreground">
                {skill.incidentsHandled ?? 0}
              </p>
            </div>
            <div className="text-center">
              <div className="flex items-center justify-center gap-1.5 text-foreground-muted mb-1">
                <Clock className="h-4 w-4" />
                <span className="text-xs">Avg Response</span>
              </div>
              <p className="text-xl font-semibold text-foreground">
                {skill.avgResponseTime ?? '-'}
              </p>
            </div>
            <div className="text-center">
              <div className="flex items-center justify-center gap-1.5 text-foreground-muted mb-1">
                <Calendar className="h-4 w-4" />
                <span className="text-xs">Last Updated</span>
              </div>
              <p className="text-xl font-semibold text-foreground">
                {formatDate(skill.updatedAt)}
              </p>
            </div>
          </div>

          {/* Author and dates */}
          <div className="flex flex-wrap items-center gap-6 text-sm text-foreground-muted mb-6">
            {skill.author && (
              <div className="flex items-center gap-2">
                <Avatar className="h-6 w-6">
                  <AvatarFallback className="text-xs">
                    {getInitials(skill.author.name)}
                  </AvatarFallback>
                </Avatar>
                <span>{skill.author.name}</span>
              </div>
            )}
            <div className="flex items-center gap-1">
              <Calendar className="h-4 w-4" />
              Created {formatDate(skill.createdAt)}
            </div>
            <div className="flex items-center gap-1">
              <UserIcon className="h-4 w-4" />
              Updated {formatDate(skill.updatedAt)}
            </div>
          </div>

          {/* Tags */}
          {skill.tags && skill.tags.length > 0 && (
            <div className="flex flex-wrap items-center gap-2 mb-6">
              <span className="text-sm text-foreground-muted">Tags:</span>
              {skill.tags.map((tag) => (
                <Badge key={tag} variant="secondary" className="text-xs">
                  {tag}
                </Badge>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      {/* Content */}
      {skill.content && (
        <Card className="border-border">
          <CardHeader className="pb-3">
            <h2 className="text-lg font-semibold text-foreground">Documentation</h2>
          </CardHeader>
          <CardContent className="pt-0">
            <MarkdownContent content={skill.content} />
          </CardContent>
        </Card>
      )}

      {/* Linked Incidents */}
      {skill.linkedIncidents && skill.linkedIncidents.length > 0 && (
        <Card className="border-border">
          <CardHeader className="pb-3">
            <h2 className="text-lg font-semibold text-foreground">
              Linked Incidents ({skill.linkedIncidents.length})
            </h2>
          </CardHeader>
          <CardContent className="pt-0">
            <div className="space-y-2">
              {skill.linkedIncidents.map((incidentId) => (
                <Link
                  key={incidentId}
                  href={`/incidents/${incidentId}`}
                  className="block p-3 bg-background-secondary rounded-lg hover:bg-background-tertiary transition-colors"
                >
                  <span className="font-medium text-foreground">{incidentId}</span>
                </Link>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      {/* Delete confirmation dialog */}
      <Dialog open={showDeleteDialog} onOpenChange={setShowDeleteDialog}>
        <DialogContent className="max-w-md">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <AlertTriangle className="h-5 w-5 text-destructive" />
              Delete Skill
            </DialogTitle>
            <DialogDescription>
              Are you sure you want to delete &ldquo;{skill.name}&rdquo;? This action cannot be undone.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter className="gap-2">
            <Button
              variant="secondary"
              onClick={() => setShowDeleteDialog(false)}
              disabled={isDeleting}
            >
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={handleDelete}
              isLoading={isDeleting}
            >
              Delete Skill
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
