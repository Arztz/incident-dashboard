'use client';

import * as React from 'react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Eye, EyeOff, Code } from 'lucide-react';

export interface SkillEditorProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  minHeight?: string;
  className?: string;
  disabled?: boolean;
}

/**
 * Simple markdown preview renderer
 */
function MarkdownPreview({ content }: { content: string }) {
  // Basic markdown rendering
  const renderMarkdown = (text: string) => {
    const lines = text.split('\n');
    const elements: React.ReactNode[] = [];
    let inCodeBlock = false;
    let inList = false;
    let listItems: string[] = [];

    const flushList = () => {
      if (listItems.length > 0) {
        elements.push(
          <ul key={`list-${elements.length}`} className="list-disc pl-5 space-y-1 my-2">
            {listItems.map((item, i) => (
              <li key={i}>{item}</li>
            ))}
          </ul>
        );
        listItems = [];
      }
      inList = false;
    };

    lines.forEach((line, index) => {
      // Code block
      if (line.startsWith('```')) {
        if (inCodeBlock) {
          elements.push(
            <pre key={`code-${index}`} className="bg-background-tertiary rounded-md p-3 overflow-x-auto my-2 text-sm font-mono">
              {elements[elements.length - 1]}
            </pre>
          );
          elements.pop();
          inCodeBlock = false;
        } else {
          flushList();
          inCodeBlock = true;
          elements.push(<code key={`code-start-${index}`} />);
        }
        return;
      }

      if (inCodeBlock) {
        const lastElement = elements[elements.length - 1] as React.ReactElement;
        elements[elements.length - 1] = React.cloneElement(lastElement, {
          children: lastElement.props.children
            ? `${lastElement.props.children}\n${line}`
            : line,
        });
        return;
      }

      // Headers
      if (line.startsWith('# ')) {
        flushList();
        elements.push(
          <h1 key={`h1-${index}`} className="text-2xl font-bold mt-6 mb-3">
            {line.slice(2)}
          </h1>
        );
        return;
      }
      if (line.startsWith('## ')) {
        flushList();
        elements.push(
          <h2 key={`h2-${index}`} className="text-xl font-semibold mt-5 mb-2">
            {line.slice(3)}
          </h2>
        );
        return;
      }
      if (line.startsWith('### ')) {
        flushList();
        elements.push(
          <h3 key={`h3-${index}`} className="text-lg font-medium mt-4 mb-2">
            {line.slice(4)}
          </h3>
        );
        return;
      }

      // List items
      if (line.match(/^[-*]\s/)) {
        listItems.push(line.slice(2));
        inList = true;
        return;
      }
      if (line.match(/^\d+\.\s/)) {
        listItems.push(line.replace(/^\d+\.\s/, ''));
        inList = true;
        return;
      }

      // Flush pending list
      if (inList && line.trim() !== '') {
        flushList();
      }

      // Skip empty lines
      if (line.trim() === '') {
        elements.push(<br key={`br-${index}`} />);
        return;
      }

      // Inline formatting
      let processedLine = line
        // Bold
        .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
        // Italic
        .replace(/\*(.*?)\*/g, '<em>$1</em>')
        // Inline code
        .replace(/`(.*?)`/g, '<code class="bg-background-secondary px-1 py-0.5 rounded text-sm font-mono">$1</code>')
        // Links
        .replace(/\[(.*?)\]\((.*?)\)/g, '<a href="$2" class="text-link underline" target="_blank" rel="noopener">$1</a>');

      elements.push(
        <p
          key={`p-${index}`}
          className="my-2"
          dangerouslySetInnerHTML={{ __html: processedLine }}
        />
      );
    });

    flushList();
    return elements;
  };

  return (
    <div className="prose prose-sm max-w-none">
      {renderMarkdown(content)}
    </div>
  );
}

/**
 * Markdown editor with preview toggle
 */
export function SkillEditor({
  value,
  onChange,
  placeholder = 'Write your skill documentation in Markdown...',
  minHeight = '400px',
  className,
  disabled = false,
}: SkillEditorProps) {
  const [showPreview, setShowPreview] = React.useState(false);
  const textareaRef = React.useRef<HTMLTextAreaElement>(null);

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    // Tab handling for indentation
    if (e.key === 'Tab') {
      e.preventDefault();
      const start = e.currentTarget.selectionStart;
      const end = e.currentTarget.selectionEnd;
      const newValue = value.substring(0, start) + '  ' + value.substring(end);
      onChange(newValue);
      // Reset cursor position
      setTimeout(() => {
        if (textareaRef.current) {
          textareaRef.current.selectionStart = start + 2;
          textareaRef.current.selectionEnd = start + 2;
        }
      }, 0);
    }
  };

  return (
    <div className={cn('space-y-2', className)}>
      {/* Toolbar */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <Code className="h-4 w-4 text-foreground-muted" />
          <span className="text-sm text-foreground-secondary">Markdown</span>
        </div>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          onClick={() => setShowPreview(!showPreview)}
          className="gap-2"
          disabled={disabled}
        >
          {showPreview ? (
            <>
              <EyeOff className="h-4 w-4" />
              Edit
            </>
          ) : (
            <>
              <Eye className="h-4 w-4" />
              Preview
            </>
          )}
        </Button>
      </div>

      {/* Editor / Preview */}
      <div
        className={cn(
          'border border-border rounded-lg overflow-hidden transition-colors',
          !showPreview && 'focus-within:ring-2 focus-within:ring-primary focus-within:border-transparent'
        )}
      >
        {showPreview ? (
          <div
            className="p-4 bg-card overflow-auto"
            style={{ minHeight }}
          >
            {value ? (
              <MarkdownPreview content={value} />
            ) : (
              <p className="text-foreground-muted italic">Nothing to preview</p>
            )}
          </div>
        ) : (
          <textarea
            ref={textareaRef}
            value={value}
            onChange={(e) => onChange(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder={placeholder}
            disabled={disabled}
            className={cn(
              'w-full p-4 bg-input text-foreground placeholder:text-foreground-muted',
              'resize-y font-mono text-sm leading-relaxed',
              'focus:outline-none',
              disabled && 'opacity-50 cursor-not-allowed'
            )}
            style={{ minHeight }}
          />
        )}
      </div>

      {/* Help text */}
      <p className="text-xs text-foreground-muted">
        Supports Markdown formatting: **bold**, *italic*, `code`, # headers, - lists
      </p>
    </div>
  );
}
