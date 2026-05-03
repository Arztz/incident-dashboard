'use client';

import * as React from 'react';
import { useRouter } from 'next/navigation';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { cn } from '@/lib/utils';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { TagInput } from '@/components/ui/tag-input';
import { SkillEditor } from '@/components/skills/skill-editor';
import { 
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Loader2, ArrowLeft, Save } from 'lucide-react';
import type { Skill, SkillCategory, SkillLevel, CreateSkillInput, UpdateSkillInput } from '@/types/skill';

// Validation schema
const skillSchema = z.object({
  name: z.string().min(3, 'Name must be at least 3 characters').max(100, 'Name must be less than 100 characters'),
  category: z.enum(['infrastructure', 'database', 'frontend', 'backend', 'serverless', 'security', 'networking']),
  level: z.enum(['beginner', 'intermediate', 'advanced', 'expert']),
  description: z.string().max(500, 'Description must be less than 500 characters').optional(),
  content: z.string().optional(),
  tags: z.array(z.string()).optional(),
});

type SkillFormData = z.infer<typeof skillSchema>;

export interface SkillFormProps {
  skill?: Skill;
  defaultValues?: Partial<SkillFormData>;
  onSubmit: (data: SkillFormData) => Promise<void>;
  onCancel?: () => void;
  isLoading?: boolean;
  className?: string;
}

export type { SkillFormData };

const categoryOptions: { value: SkillCategory; label: string }[] = [
  { value: 'infrastructure', label: 'Infrastructure' },
  { value: 'database', label: 'Database' },
  { value: 'frontend', label: 'Frontend' },
  { value: 'backend', label: 'Backend' },
  { value: 'serverless', label: 'Serverless' },
  { value: 'security', label: 'Security' },
  { value: 'networking', label: 'Networking' },
];

const levelOptions: { value: SkillLevel; label: string; description: string }[] = [
  { value: 'beginner', label: 'Beginner', description: 'Basic knowledge, requires guidance' },
  { value: 'intermediate', label: 'Intermediate', description: 'Can handle common issues independently' },
  { value: 'advanced', label: 'Advanced', description: 'Expert in most scenarios, mentors others' },
  { value: 'expert', label: 'Expert', description: 'Deep expertise, drives solutions for complex issues' },
];

/**
 * SkillForm handles both create and edit operations
 */
export function SkillForm({
  skill,
  defaultValues,
  onSubmit,
  onCancel,
  isLoading = false,
  className,
}: SkillFormProps) {
  const router = useRouter();
  const [contentValue, setContentValue] = React.useState(defaultValues?.content || skill?.content || '');

  const {
    register,
    handleSubmit,
    control,
    watch,
    setValue,
    formState: { errors },
  } = useForm<SkillFormData>({
    resolver: zodResolver(skillSchema),
    defaultValues: {
      name: skill?.name || defaultValues?.name || '',
      category: skill?.category || defaultValues?.category || 'infrastructure',
      level: skill?.level || defaultValues?.level || 'intermediate',
      description: skill?.description || defaultValues?.description || '',
      content: skill?.content || defaultValues?.content || '',
      tags: skill?.tags || defaultValues?.tags || [],
    },
  });

  const watchedCategory = watch('category');
  const watchedLevel = watch('level');

  const handleFormSubmit = async (data: SkillFormData) => {
    await onSubmit({
      ...data,
      content: contentValue,
    });
  };

  const handleCancel = () => {
    if (onCancel) {
      onCancel();
    } else {
      router.push('/skills');
    }
  };

  return (
    <form onSubmit={handleSubmit(handleFormSubmit)} className={cn('space-y-6', className)}>
      {/* Basic Information */}
      <Card className="border-border">
        <CardHeader className="pb-4">
          <CardTitle className="text-lg">Basic Information</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4 pt-0">
          {/* Name */}
          <div className="space-y-2">
            <Label htmlFor="name" className="required">
              Skill Name
            </Label>
            <Input
              id="name"
              placeholder="e.g., Kubernetes Troubleshooting"
              {...register('name')}
              className={errors.name ? 'border-destructive' : ''}
            />
            {errors.name && (
              <p className="text-sm text-destructive">{errors.name.message}</p>
            )}
          </div>

          {/* Category and Level - Two columns on larger screens */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {/* Category */}
            <div className="space-y-2">
              <Label htmlFor="category" className="required">
                Category
              </Label>
              <Select
                value={watchedCategory}
                onValueChange={(value) => setValue('category', value as SkillCategory)}
              >
                <SelectTrigger id="category" className={errors.category ? 'border-destructive' : ''}>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {categoryOptions.map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                      {option.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {errors.category && (
                <p className="text-sm text-destructive">{errors.category.message}</p>
              )}
            </div>

            {/* Level */}
            <div className="space-y-2">
              <Label htmlFor="level" className="required">
                Level
              </Label>
              <Select
                value={watchedLevel}
                onValueChange={(value) => setValue('level', value as SkillLevel)}
              >
                <SelectTrigger id="level" className={errors.level ? 'border-destructive' : ''}>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {levelOptions.map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                      <div>
                        <span>{option.label}</span>
                        <span className="text-foreground-muted text-xs ml-2">
                          ({option.description})
                        </span>
                      </div>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {errors.level && (
                <p className="text-sm text-destructive">{errors.level.message}</p>
              )}
            </div>
          </div>

          {/* Description */}
          <div className="space-y-2">
            <Label htmlFor="description">
              Description
            </Label>
            <textarea
              id="description"
              placeholder="Brief description of what this skill covers..."
              {...register('description')}
              className={cn(
                'flex min-h-[100px] w-full rounded-md border border-border bg-input-background px-3 py-2 text-sm',
                'ring-offset-background placeholder:text-foreground-muted',
                'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:border-transparent',
                'disabled:cursor-not-allowed disabled:opacity-50',
                errors.description && 'border-destructive'
              )}
            />
            {errors.description && (
              <p className="text-sm text-destructive">{errors.description.message}</p>
            )}
          </div>

          {/* Tags */}
          <div className="space-y-2">
            <Label htmlFor="tags">Tags</Label>
            <TagInput
              id="tags"
              placeholder="Add tags..."
              value={watch('tags') || []}
              onChange={(tags) => setValue('tags', tags)}
            />
            <p className="text-xs text-foreground-muted">
              Add relevant tags to help categorize and find this skill
            </p>
          </div>
        </CardContent>
      </Card>

      {/* Content / Documentation */}
      <Card className="border-border">
        <CardHeader className="pb-4">
          <CardTitle className="text-lg">Documentation</CardTitle>
          <p className="text-sm text-foreground-secondary">
            Write detailed documentation in Markdown to help others understand and apply this skill
          </p>
        </CardHeader>
        <CardContent className="pt-0">
          <SkillEditor
            value={contentValue}
            onChange={setContentValue}
            placeholder="Write your skill documentation in Markdown...

# Overview
Describe what this skill covers...

## Common Issues
1. Issue description
2. Solution steps

## Best Practices
- Tip 1
- Tip 2"
            minHeight="400px"
          />
        </CardContent>
      </Card>

      {/* Actions */}
      <div className="flex items-center justify-end gap-3 pt-4 border-t border-border">
        <Button
          type="button"
          variant="secondary"
          onClick={handleCancel}
          disabled={isLoading}
        >
          <ArrowLeft className="h-4 w-4 mr-2" />
          Cancel
        </Button>
        <Button
          type="submit"
          disabled={isLoading}
          className="gap-2"
        >
          {isLoading ? (
            <>
              <Loader2 className="h-4 w-4 animate-spin" />
              Saving...
            </>
          ) : (
            <>
              <Save className="h-4 w-4" />
              {skill ? 'Update Skill' : 'Create Skill'}
            </>
          )}
        </Button>
      </div>
    </form>
  );
}
