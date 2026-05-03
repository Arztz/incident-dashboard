'use client';

import * as React from 'react';
import { useRouter, useParams } from 'next/navigation';
import { Skeleton } from '@/components/ui/skeleton';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { SkillForm } from '@/components/skills/skill-form';
import { useSkill, useUpdateSkill } from '@/hooks/useSkills';
import type { SkillFormData } from '@/components/skills/skill-form';
import type { UpdateSkillInput } from '@/types/skill';
import { AlertCircle } from 'lucide-react';

export default function EditSkillPage() {
  const router = useRouter();
  const params = useParams();
  const skillId = params.id as string;
  
  const { data: skill, isLoading, error } = useSkill(skillId);
  const updateSkill = useUpdateSkill();

  const handleSubmit = async (data: SkillFormData) => {
    try {
      await updateSkill.mutateAsync({ id: skillId, data: data as UpdateSkillInput });
      router.push(`/skills/${skillId}`);
    } catch (error) {
      console.error('Failed to update skill:', error);
      throw error;
    }
  };

  const handleCancel = () => {
    router.push(`/skills/${skillId}`);
  };

  if (isLoading) {
    return (
      <div className="p-6 lg:p-8 max-w-4xl mx-auto">
        <div className="mb-8">
          <Skeleton className="h-10 w-48 mb-2" />
          <Skeleton className="h-5 w-64" />
        </div>
        <div className="space-y-6">
          <Skeleton className="h-64 w-full" />
          <Skeleton className="h-96 w-full" />
        </div>
      </div>
    );
  }

  if (error || !skill) {
    return (
      <div className="p-6 lg:p-8 max-w-4xl mx-auto">
        <Alert variant="destructive">
          <AlertCircle className="h-4 w-4" />
          <AlertDescription>
            {error?.message || 'Skill not found'}
          </AlertDescription>
        </Alert>
      </div>
    );
  }

  return (
    <div className="p-6 lg:p-8 max-w-4xl mx-auto">
      {/* Page Header */}
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-foreground">Edit Skill</h1>
        <p className="text-foreground-secondary mt-2">
          Update your skill documentation and details
        </p>
      </div>

      {/* Form */}
      <SkillForm
        skill={skill}
        onSubmit={handleSubmit}
        onCancel={handleCancel}
        isLoading={updateSkill.isPending}
      />
    </div>
  );
}
