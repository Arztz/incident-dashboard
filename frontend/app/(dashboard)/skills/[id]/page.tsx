'use client';

import * as React from 'react';
import { useRouter, useParams } from 'next/navigation';
import { Skeleton } from '@/components/ui/skeleton';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { SkillDetail } from '@/components/skills/skill-detail';
import { useSkill, useDeleteSkill } from '@/hooks/useSkills';
import { AlertCircle } from 'lucide-react';

export default function SkillDetailPage() {
  const router = useRouter();
  const params = useParams();
  const skillId = params.id as string;
  
  const { data: skill, isLoading, error } = useSkill(skillId);
  const deleteSkill = useDeleteSkill();

  const handleEdit = () => {
    router.push(`/skills/${skillId}/edit`);
  };

  const handleDelete = async () => {
    try {
      await deleteSkill.mutateAsync(skillId);
      router.push('/skills');
    } catch (error) {
      console.error('Failed to delete skill:', error);
      throw error;
    }
  };

  const handleLinkIncident = () => {
    // TODO: Implement link incident modal
    console.log('Link incident to skill:', skillId);
  };

  if (isLoading) {
    return (
      <div className="p-6 lg:p-8">
        <Skeleton className="h-6 w-32 mb-6" />
        <Skeleton className="h-64 w-full mb-4" />
        <Skeleton className="h-48 w-full" />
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
    <div className="p-6 lg:p-8 max-w-5xl mx-auto">
      <SkillDetail
        skill={skill}
        onEdit={handleEdit}
        onDelete={handleDelete}
        onLinkIncident={handleLinkIncident}
      />
    </div>
  );
}
