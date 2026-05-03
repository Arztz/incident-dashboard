'use client';

import * as React from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { useSessionStorage } from '@/hooks/useSessionStorage';
import { SkillForm } from '@/components/skills/skill-form';
import { useCreateSkill } from '@/hooks/useSkills';
import type { SkillFormData } from '@/components/skills/skill-form';
import type { CreateSkillInput } from '@/types/skill';

export default function NewSkillPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const createSkill = useCreateSkill();

  // Parse pre-filled data from URL params (from SkillSuggestion)
  const prefillData = React.useMemo(() => ({
    title: searchParams.get('title') || '',
    category: searchParams.get('category') as CreateSkillInput['category'] || undefined,
    content: searchParams.get('content') || '',
    linkedIncident: searchParams.get('linkedIncident') || undefined,
  }), [searchParams]);

  const handleSubmit = async (data: SkillFormData) => {
    try {
      const skill = await createSkill.mutateAsync(data as CreateSkillInput);
      router.push(`/skills/${skill.id}`);
    } catch (error) {
      console.error('Failed to create skill:', error);
      throw error; // Re-throw to show error state in form
    }
  };

  const handleCancel = () => {
    router.push('/skills');
  };

  return (
    <div className="p-6 lg:p-8 max-w-4xl mx-auto">
      {/* Page Header */}
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-foreground">Create New Skill</h1>
        <p className="text-foreground-secondary mt-2">
          Document your expertise to help your team handle similar incidents faster
        </p>
      </div>

      {/* Form */}
      <SkillForm
        onSubmit={handleSubmit}
        onCancel={handleCancel}
        isLoading={createSkill.isPending}
        defaultValues={{
          name: prefillData.title,
          category: prefillData.category,
          content: prefillData.content,
        }}
      />
    </div>
  );
}
