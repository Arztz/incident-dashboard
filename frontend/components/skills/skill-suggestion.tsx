'use client';

import * as React from 'react';
import { useRouter } from 'next/navigation';
import { cn } from '@/lib/utils';
import { Card, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { 
  Sparkles, 
  Lightbulb, 
  X, 
  ChevronRight,
  BookOpen,
} from 'lucide-react';
import type { Incident } from '@/types/incident';

export interface SkillSuggestionProps {
  incident: Incident;
  onDismiss?: () => void;
  className?: string;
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
 * Extract key phrases from resolution text to suggest as skill name
 */
function extractKeyPhrases(text: string): string[] {
  if (!text || text.length < 50) return [];
  
  // Simple extraction - look for common patterns
  const phrases: string[] = [];
  
  // Look for solution patterns like "the fix was...", "solution was...", etc.
  const patterns = [
    /(?:the (?:fix|solution|answer|remedy) (?:was|involved|required)\s+)(.*?)(?:\.|$)/gi,
    /(?:restarted|restarting|reconfigured|updated|replaced|fixed)\s+([^-]+?)(?:\.|$)/gi,
    /(?:error|issue|problem) (?:was|is)\s+([^-]+?)(?:\.|$)/gi,
  ];
  
  patterns.forEach(pattern => {
    let match;
    while ((match = pattern.exec(text)) !== null) {
      const phrase = match[1].trim();
      if (phrase.length > 10 && phrase.length < 100) {
        phrases.push(phrase);
      }
    }
  });
  
  // Return top 3 unique phrases
  return Array.from(new Set(phrases)).slice(0, 3);
}

/**
 * SkillSuggestion shows a banner to create a skill from a resolved incident
 */
export function SkillSuggestion({ incident, onDismiss, className }: SkillSuggestionProps) {
  const router = useRouter();
  const [isDismissed, setIsDismissed] = React.useState(false);
  const [suggestedPhrases] = React.useState(() => extractKeyPhrases(incident.resolution || ''));

  // Only show for resolved incidents with resolution text 50+ characters
  if (!incident.resolution || incident.resolution.length < 50 || isDismissed) {
    return null;
  }

  const handleCreateSkill = () => {
    // Navigate to create skill page with pre-filled data
    const params = new URLSearchParams({
      title: suggestedPhrases[0] || 'New Skill',
      category: 'infrastructure', // default category
      content: `# ${suggestedPhrases[0] || 'Skill'}\n\n## Problem\n\n${incident.description || 'Describe the problem...'}\n\n## Solution\n\n${incident.resolution || 'Describe the solution...'}\n\n## Tags\n\n${incident.tags?.join(', ') || ''}`,
      linkedIncident: incident.id,
    });
    router.push(`/skills/new?${params.toString()}`);
  };

  const handleDismiss = () => {
    setIsDismissed(true);
    onDismiss?.();
  };

  return (
    <Card
      className={cn(
        'bg-gradient-to-r from-accent-bg to-info-bg border-accent/30',
        'overflow-hidden relative',
        className
      )}
    >
      <CardContent className="py-4 px-5">
        <div className="flex items-start gap-4">
          {/* Icon */}
          <div className="w-10 h-10 bg-accent/20 rounded-full flex items-center justify-center flex-shrink-0">
            <Sparkles className="h-5 w-5 text-accent" />
          </div>

          {/* Content */}
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2 mb-1">
              <h4 className="font-semibold text-foreground flex items-center gap-2">
                <Lightbulb className="h-4 w-4 text-accent" />
                Create a Skill from this Resolution?
              </h4>
              <Badge variant="secondary" className="bg-status-resolved-bg text-status-resolved text-xs">
                Resolved {incident.resolved_at ? formatDate(incident.resolved_at) : ''}
              </Badge>
            </div>
            
            <p className="text-sm text-foreground-secondary mb-3">
              Turn this resolution into a reusable skill to help your team handle similar incidents faster.
            </p>

            {/* Suggested phrases */}
            {suggestedPhrases.length > 0 && (
              <div className="mb-3">
                <p className="text-xs text-foreground-muted mb-1.5">Suggested skill name:</p>
                <div className="flex flex-wrap gap-2">
                  {suggestedPhrases.map((phrase, index) => (
                    <span
                      key={index}
                      className="text-xs bg-accent/20 text-accent px-2 py-1 rounded border border-accent/30"
                    >
                      {phrase}
                    </span>
                  ))}
                </div>
              </div>
            )}

            {/* Actions */}
            <div className="flex items-center gap-2">
              <Button
                variant="default"
                size="sm"
                onClick={handleCreateSkill}
                className="gap-2"
              >
                <BookOpen className="h-4 w-4" />
                Create Skill
                <ChevronRight className="h-3 w-3" />
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onClick={handleDismiss}
                className="text-foreground-muted hover:text-foreground"
              >
                Maybe Later
              </Button>
            </div>
          </div>

          {/* Dismiss button */}
          <button
            onClick={handleDismiss}
            className="absolute top-3 right-3 p-1 text-foreground-muted hover:text-foreground transition-colors rounded hover:bg-background-secondary"
            aria-label="Dismiss suggestion"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
      </CardContent>
    </Card>
  );
}
