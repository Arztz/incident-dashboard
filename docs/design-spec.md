# Incident Dashboard — Design Specifications

**Version:** 1.0  
**Date:** 2026-05-02  
**Status:** Draft

---

## Table of Contents

1. [Color System](#1-color-system)
2. [Typography](#2-typography)
3. [Spacing System](#3-spacing-system)
4. [Component Specifications](#4-component-specifications)
5. [Responsive Breakpoints](#5-responsive-breakpoints)
6. [Icons & Visual Elements](#6-icons--visual-elements)

---

## 1. Color System

### 1.1 Core Theme Colors

```css
/* Light Mode (Default) */
:root {
  /* Backgrounds */
  --background: #ffffff;
  --background-secondary: #f8fafc;
  --background-tertiary: #f1f5f9;
  
  /* Foregrounds */
  --foreground: #0f172a;
  --foreground-secondary: #475569;
  --foreground-muted: #64748b;
  
  /* Cards & Surfaces */
  --card: #ffffff;
  --card-hover: #f8fafc;
  --card-border: #e2e8f0;
  
  /* Borders & Dividers */
  --border: #e2e8f0;
  --border-hover: #cbd5e1;
  
  /* Input backgrounds */
  --input: #ffffff;
  --input-background: #f8fafc;
  
  /* Primary Action */
  --primary: #2563eb;
  --primary-foreground: #ffffff;
  --primary-hover: #1d4ed8;
  --primary-active: #1e40af;
  
  /* Secondary */
  --secondary: #f1f5f9;
  --secondary-foreground: #334155;
  --secondary-hover: #e2e8f0;
  
  /* Destructive */
  --destructive: #dc2626;
  --destructive-foreground: #ffffff;
  --destructive-hover: #b91c1c;
  
  /* Ghost/Link */
  --ghost: transparent;
  --link: #2563eb;
}

/* Dark Mode */
.dark {
  /* Backgrounds */
  --background: #0f172a;
  --background-secondary: #1e293b;
  --background-tertiary: #334155;
  
  /* Foregrounds */
  --foreground: #f1f5f9;
  --foreground-secondary: #cbd5e1;
  --foreground-muted: #94a3b8;
  
  /* Cards & Surfaces */
  --card: #1e293b;
  --card-hover: #334155;
  --card-border: #334155;
  
  /* Borders & Dividers */
  --border: #334155;
  --border-hover: #475569;
  
  /* Input backgrounds */
  --input: #1e293b;
  --input-background: #0f172a;
  
  /* Primary Action */
  --primary: #3b82f6;
  --primary-foreground: #ffffff;
  --primary-hover: #60a5fa;
  --primary-active: #2563eb;
  
  /* Secondary */
  --secondary: #334155;
  --secondary-foreground: #f1f5f9;
  --secondary-hover: #475569;
  
  /* Destructive */
  --destructive: #ef4444;
  --destructive-foreground: #ffffff;
  --destructive-hover: #f87171;
  
  /* Ghost/Link */
  --ghost: transparent;
  --link: #60a5fa;
}
```

### 1.2 Status Colors

```css
/* Incident Status */
--status-open: #ef4444;          /* Red - Active, needs attention */
--status-open-bg: #fef2f2;
--status-open-border: #fecaca;

--status-investigating: #f59e0b; /* Amber - In progress */
--status-investigating-bg: #fffbeb;
--status-investigating-border: #fde68a;

--status-resolved: #10b981;      /* Green - Complete */
--status-resolved-bg: #ecfdf5;
--status-resolved-border: #a7f3d0;
```

### 1.3 Priority Colors

```css
/* Priority */
--priority-urgent: #dc2626;      /* Red - Immediate attention */
--priority-urgent-bg: #fef2f2;
--priority-urgent-text: #991b1b;

--priority-normal: #64748b;      /* Gray - Standard handling */
--priority-normal-bg: #f1f5f9;
--priority-normal-text: #475569;
```

### 1.4 Severity Colors

```css
/* Severity (for detailed classification) */
--severity-critical: #dc2626;    /* Red - System down */
--severity-critical-bg: #fef2f2;
--severity-critical-border: #fecaca;

--severity-high: #f97316;        /* Orange - Major impact */
--severity-high-bg: #fff7ed;
--severity-high-border: #fed7aa;

--severity-medium: #eab308;      /* Yellow - Moderate impact */
--severity-medium-bg: #fefce8;
--severity-medium-border: #fef08a;

--severity-low: #22c55e;         /* Green - Minor impact */
--severity-low-bg: #f0fdf4;
--severity-low-border: #bbf7d0;
```

### 1.5 Semantic Colors

```css
/* Success, Warning, Error, Info */
--success: #10b981;
--success-bg: #ecfdf5;
--success-text: #065f46;

--warning: #f59e0b;
--warning-bg: #fffbeb;
--warning-text: #92400e;

--error: #ef4444;
--error-bg: #fef2f2;
--error-text: #991b1b;

--info: #3b82f6;
--info-bg: #eff6ff;
--info-text: #1e40af;

/* Accent colors for highlights */
--accent: #8b5cf6;               /* Purple - AI/semantic features */
--accent-bg: #f5f3ff;
--accent-text: #5b21b6;

--highlight: #fbbf24;            /* Yellow - Search highlights */
--highlight-bg: #fffbeb;
```

---

## 2. Typography

### 2.1 Font Family

```css
/* Primary Font (Body) */
--font-sans: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;

/* Monospace Font (Code, Technical) */
--font-mono: 'JetBrains Mono', 'Fira Code', 'SF Mono', Consolas, monospace;

/* Font Display (Headings - optional override) */
--font-display: 'Inter', var(--font-sans);
```

### 2.2 Font Sizes

```css
/* Font Sizes - Tailwind-inspired scale */
--text-xs: 0.75rem;       /* 12px - Labels, metadata */
--text-sm: 0.875rem;      /* 14px - Secondary text, table cells */
--text-base: 1rem;        /* 16px - Body text */
--text-lg: 1.125rem;      /* 18px - Large body text */
--text-xl: 1.25rem;       /* 20px - Section headers */
--text-2xl: 1.5rem;       /* 24px - Page titles */
--text-3xl: 1.875rem;     /* 30px - Main page headers */
--text-4xl: 2.25rem;      /* 36px - Hero text */

/* Line Heights */
--leading-none: 1;
--leading-tight: 1.25;
--leading-snug: 1.375;
--leading-normal: 1.5;
--leading-relaxed: 1.625;

/* Font Weights */
--font-normal: 400;
--font-medium: 500;
--font-semibold: 600;
--font-bold: 700;
```

### 2.3 Typography Scale

```css
/* Headings */
h1, .h1 {
  font-size: var(--text-3xl);
  font-weight: var(--font-bold);
  line-height: var(--leading-tight);
  letter-spacing: -0.025em;
}

h2, .h2 {
  font-size: var(--text-2xl);
  font-weight: var(--font-semibold);
  line-height: var(--leading-tight);
}

h3, .h3 {
  font-size: var(--text-xl);
  font-weight: var(--font-semibold);
  line-height: var(--leading-snug);
}

h4, .h4 {
  font-size: var(--text-lg);
  font-weight: var(--font-medium);
  line-height: var(--leading-snug);
}

h5, .h5 {
  font-size: var(--text-base);
  font-weight: var(--font-medium);
  line-height: var(--leading-normal);
}

h6, .h6 {
  font-size: var(--text-sm);
  font-weight: var(--font-medium);
  line-height: var(--leading-normal);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

/* Body */
body, .body {
  font-size: var(--text-base);
  font-weight: var(--font-normal);
  line-height: var(--leading-normal);
  color: var(--foreground);
}

.text-secondary {
  color: var(--foreground-secondary);
}

.text-muted {
  color: var(--foreground-muted);
}

/* Small */
small, .small {
  font-size: var(--text-sm);
}

/* Code */
code, .code {
  font-family: var(--font-mono);
  font-size: 0.875em;
  background-color: var(--background-secondary);
  padding: 0.125em 0.375em;
  border-radius: 4px;
  font-weight: var(--font-medium);
}

pre, .pre {
  font-family: var(--font-mono);
  font-size: var(--text-sm);
  line-height: var(--leading-relaxed);
  background-color: var(--background-tertiary);
  padding: 1rem;
  border-radius: 8px;
  overflow-x: auto;
}
```

---

## 3. Spacing System

### 3.1 Base Unit

```css
/* Base unit: 4px */
--spacing-unit: 0.25rem;  /* 4px */

/* Spacing Scale */
--space-0: 0;              /* 0px */
--space-1: 0.25rem;       /* 4px */
--space-2: 0.5rem;        /* 8px */
--space-3: 0.75rem;       /* 12px */
--space-4: 1rem;          /* 16px */
--space-5: 1.25rem;       /* 20px */
--space-6: 1.5rem;        /* 24px */
--space-8: 2rem;          /* 32px */
--space-10: 2.5rem;       /* 40px */
--space-12: 3rem;         /* 48px */
--space-16: 4rem;         /* 64px */
--space-20: 5rem;         /* 80px */
--space-24: 6rem;         /* 96px */
```

### 3.2 Component Spacing

```css
/* Padding */
--padding-xs: var(--space-1);     /* 4px - Tight spacing */
--padding-sm: var(--space-2);     /* 8px - Compact spacing */
--padding-md: var(--space-4);     /* 16px - Default spacing */
--padding-lg: var(--space-6);     /* 24px - Section spacing */
--padding-xl: var(--space-8);     /* 32px - Large sections */
--padding-2xl: var(--space-12);   /* 48px - Page margins */

/* Margins */
--margin-xs: var(--space-1);      /* 4px */
--margin-sm: var(--space-2);      /* 8px */
--margin-md: var(--space-4);      /* 16px */
--margin-lg: var(--space-6);      /* 24px */
--margin-xl: var(--space-8);      /* 32px */
--margin-2xl: var(--space-12);    /* 48px */

/* Gap (for flex/grid) */
--gap-xs: var(--space-1);         /* 4px */
--gap-sm: var(--space-2);         /* 8px */
--gap-md: var(--space-4);         /* 16px */
--gap-lg: var(--space-6);         /* 24px */
--gap-xl: var(--space-8);         /* 32px */
```

### 3.3 Layout Spacing

```css
/* Page padding */
--page-padding-x: var(--space-6);     /* 24px mobile */
--page-padding-y: var(--space-4);     /* 16px mobile */

@media (min-width: 768px) {
  --page-padding-x: var(--space-8);    /* 32px tablet */
  --page-padding-y: var(--space-6);    /* 24px tablet */
}

@media (min-width: 1024px) {
  --page-padding-x: var(--space-8);    /* 32px desktop */
  --page-padding-y: var(--space-6);    /* 24px desktop */
}

/* Card padding */
--card-padding: var(--space-6);        /* 24px */
--card-padding-sm: var(--space-4);     /* 16px */

/* Form spacing */
--form-field-gap: var(--space-4);      /* 16px between fields */
--form-section-gap: var(--space-6);    /* 24px between sections */
--form-label-gap: var(--space-2);      /* 8px between label and input */
```

---

## 4. Component Specifications

### 4.1 Button

| Variant | Background | Text | Border | Use Case |
|---------|------------|------|--------|----------|
| **Primary** | `--primary` | White | None | Main actions, submit |
| **Secondary** | `--secondary` | `--foreground` | `--border` | Secondary actions |
| **Ghost** | Transparent | `--foreground` | None | Tertiary, inline |
| **Destructive** | `--destructive` | White | None | Delete actions |
| **Link** | Transparent | `--link` | Underline | Navigation, text buttons |

**Button States:**

| State | Primary | Secondary | Ghost |
|-------|---------|-----------|-------|
| Default | Blue bg, white text | Gray bg, dark text | Transparent |
| Hover | Darker blue (`--primary-hover`) | Darker gray (`--secondary-hover`) | Light gray bg |
| Active | Even darker (`--primary-active`) | Darker (`--secondary-active`) | Gray bg |
| Disabled | 50% opacity, cursor not-allowed | 50% opacity, cursor not-allowed | 50% opacity |
| Loading | Spinner icon, text unchanged | Spinner icon | Spinner icon |

**Button Sizes:**

| Size | Height | Padding | Font | Border Radius |
|------|--------|---------|------|--------------|
| **sm** | 32px | 8px 12px | `--text-sm` | 6px |
| **md** | 40px | 10px 16px | `--text-base` | 8px |
| **lg** | 48px | 12px 20px | `--text-lg` | 8px |

**Accessibility:**
- Minimum tap target: 44px height
- Focus ring: 2px solid `--primary` with 2px offset
- Screen reader: `aria-label` for icon-only buttons

---

### 4.2 Input

| State | Border | Background | Text | Label |
|-------|--------|------------|------|-------|
| **Default** | `--border` | `--input-background` | `--foreground` | Above field |
| **Hover** | `--border-hover` | `--input-background` | `--foreground` | — |
| **Focus** | `--primary` (2px) | `--input` | `--foreground` | — |
| **Error** | `--error` (2px) | `--input` | `--foreground` | Red label |
| **Disabled** | `--border` | `--background-tertiary` | `--foreground-muted` | Muted |

**Input Variants:**

| Type | Height | Padding | Placeholder |
|------|--------|---------|-------------|
| **Text** | 40px | 10px 14px | Gray text |
| **Search** | 40px | 10px 14px | With search icon left |
| **Textarea** | Auto | 12px 14px | Gray text |
| **Select** | 40px | 10px 14px | — |
| **Tags Input** | Auto | 8px 12px | Chips inside |

**Input Sizes:**
- sm: 32px height, `--text-sm` font
- md: 40px height, `--text-base` font
- lg: 48px height, `--text-lg` font

**Error Message:**
- Red text (`--error`) below input
- Font size `--text-sm`
- Icon prefix (warning circle)

**Accessibility:**
- `id` and `aria-describedby` for error messages
- `aria-invalid="true"` on error
- Clear button for search inputs

---

### 4.3 Table Row

| State | Background | Border | Action Visibility |
|-------|------------|--------|------------------|
| **Default** | `--card` | Bottom border | Hidden |
| **Hover** | `--card-hover` | Bottom border | Row actions visible |
| **Selected** | `--primary`/`--accent` (5% opacity) | Left accent border | Visible |

**Table Specifications:**
- Row height: 64px minimum
- Cell padding: 16px horizontal
- Header row: `--background-secondary`, uppercase `--text-xs`
- Zebra striping: Optional, `--background-secondary` for odd rows
- Sortable columns: Sort icon, click to toggle

**Responsive:**
- Mobile: Horizontal scroll container
- Tablet: Collapsible columns
- Desktop: Full columns

---

### 4.4 Status Badge

| Status | Background | Text | Icon | Dot |
|--------|------------|------|------|-----|
| **open** | `--status-open-bg` | `--status-open` | — | 8px `--status-open` circle |
| **investigating** | `--status-investigating-bg` | `--status-investigating` | — | 8px `--status-investigating` circle |
| **resolved** | `--status-resolved-bg` | `--status-resolved` | ✓ (check) | 8px `--status-resolved` circle |

**Badge Specs:**
- Padding: 4px 10px
- Font: `--text-xs` semibold
- Border radius: 9999px (pill)
- Uppercase text

**Accessibility:**
- `role="status"` for live updates
- Color not sole indicator (include text/icon)

---

### 4.5 Priority Badge

| Priority | Icon | Color | Badge |
|----------|------|-------|-------|
| **urgent** | ⚡ (zap) | `--priority-urgent` | Pill badge with icon |
| **normal** | — | `--priority-normal` | Subtle outline badge |

**Badge Specs:**
- urgent: Solid `--priority-urgent-bg` background, `--priority-urgent` text
- normal: Outline only (`--border`), `--foreground-muted` text

**Accessibility:**
- Icon + text combination
- Not color-only

---

### 4.6 Tag

| State | Background | Border | Text | Close Button |
|-------|------------|--------|------|--------------|
| **Default** | `--background-secondary` | `--border` | `--foreground` | — |
| **Hover** | `--background-tertiary` | `--border-hover` | `--foreground` | — |
| **Removable** | Same | Same | Same | × icon, hover red |

**Tag Specs:**
- Padding: 4px 8px
- Font: `--text-sm` medium
- Border radius: 6px
- Gap between tags: 8px
- Max visible: 3, then "+N" overflow tag

**Accessibility:**
- `role="list"` for tag container
- `aria-label="Remove [tag]"` on close button

---

### 4.7 Search Bar

| State | Width | Icon | Behavior |
|-------|-------|------|----------|
| **Collapsed** | Min 300px | Magnifying glass | Click to focus |
| **Expanded** | 100% (modal) | Magnifying glass | Typing triggers results |
| **With Results** | Full | Spinner (loading) | Results dropdown |
| **No Results** | Full | — | "No results" message |

**Global Search (Cmd+K):**
- Modal overlay with blur backdrop
- Centered, max-width 600px
- Auto-focus on open
- Debounce: 300ms
- Show recent searches when empty
- Keyboard: ↑↓ navigate, Enter select, Esc close

**Inline Search:**
- Input in header or sidebar
- Dropdown results (max 5)
- Click outside to close
- "Search all..." link for full results

**Accessibility:**
- `role="combobox"` with `aria-expanded`
- `aria-autocomplete="list"`
- Live region for result count

---

### 4.8 Card

| State | Shadow | Border | Transform |
|-------|--------|--------|-----------|
| **Default** | None | `--card-border` | None |
| **Hover** | `0 4px 12px rgba(0,0,0,0.1)` | `--border-hover` | None |
| **Selected** | None | 2px `--primary` | Left accent |
| **Loading** | — | — | Skeleton overlay |

**Card Variants:**
- **Flat**: No shadow, subtle border
- **Elevated**: Subtle shadow
- **Interactive**: Cursor pointer, hover state

**Card Specs:**
- Padding: `--card-padding` (24px)
- Border radius: 12px
- Background: `--card`

**Responsive:**
- Mobile: Full width, stacked
- Tablet: 2 columns
- Desktop: 3 columns for grid

---

### 4.9 Empty State

**Components:**
- Icon (64px, muted color)
- Headline (h3)
- Description (text-secondary, max 2 lines)
- Primary CTA button
- Optional secondary action link

**Variants:**
| Context | Icon | Headline | CTA |
|---------|------|----------|-----|
| No incidents | 📋 | "No incidents yet" | "Add First Incident" |
| No skills | 📚 | "No skills yet" | "Create First Skill" |
| No search results | 🔍 | "No results found" | "Clear Search" |

**Layout:**
- Centered vertically and horizontally
- Max-width: 400px
- Gap between elements: 16px

---

### 4.10 Modal / Dialog

**Specifications:**
- Backdrop: Black 50% opacity
- Modal: White/dark card, centered
- Max-width: 480px (small), 640px (medium), 800px (large)
- Padding: 24px
- Border radius: 16px
- Shadow: Large elevation

**Header:**
- Title (h3)
- Optional description
- Optional close button (×)

**Footer:**
- Action buttons right-aligned
- Cancel (secondary) then Primary/Confirm
- Destructive actions: Red "Delete" button

**Accessibility:**
- `role="dialog"` with `aria-modal="true"`
- Focus trap inside modal
- Esc to close
- Focus returns to trigger element on close

---

### 4.11 Toast / Notification

**Variants:**
| Type | Color | Icon | Use Case |
|------|-------|------|----------|
| **Success** | Green | ✓ | "Saved successfully" |
| **Error** | Red | × | "Failed to save" |
| **Warning** | Amber | ⚠ | "Unsaved changes" |
| **Info** | Blue | ℹ | "Skill suggestion available" |

**Specifications:**
- Position: Top-right, 24px from edges
- Width: 360px max
- Padding: 16px
- Border radius: 8px
- Shadow: Medium elevation
- Auto-dismiss: 5 seconds (configurable)

**Behavior:**
- Stack vertically (max 3)
- Slide in from right
- Fade out on dismiss
- Close button on hover

**Accessibility:**
- `role="alert"` for errors
- `role="status"` for info
- `aria-live="polite"`

---

### 4.12 Skeleton / Loading

**Skeleton Component:**
- Background: `--background-tertiary`
- Animation: Shimmer gradient left-to-right
- Timing: 1.5s infinite

**Skeleton Variants:**
| Component | Skeleton Shape |
|-----------|----------------|
| Text | Rectangle, variable width |
| Title | Rectangle, 60% width |
| Avatar | Circle, 40px |
| Card | Rounded rectangle, 100% width |
| Table Row | Full-width rectangle, 64px height |
| Image | Square/rectangle with aspect ratio |

**Spinner:**
- 20px for inline, 40px for page
- Border: 3px solid `--border`
- Border-top: 3px `--primary`
- Animation: 0.8s linear infinite

---

## 5. Responsive Breakpoints

### 5.1 Breakpoints

```css
/* Base (Mobile) */
--breakpoint-sm: 640px;   /* Large phones */
--breakpoint-md: 768px;   /* Tablets */
--breakpoint-lg: 1024px;  /* Desktop/Laptop */
--breakpoint-xl: 1280px;  /* Large desktop */
--breakpoint-2xl: 1536px; /* Extra large */
```

### 5.2 Layout Grid

| Breakpoint | Columns | Gutter | Container |
|------------|---------|--------|-----------|
| **Mobile** (<768px) | 4 | 16px | Full width, 16px padding |
| **Tablet** (768-1024px) | 8 | 24px | Full width, 32px padding |
| **Desktop** (>1024px) | 12 | 24px | Max 1400px, centered |

### 5.3 Sidebar Behavior

| Breakpoint | State | Width | Behavior |
|------------|-------|-------|----------|
| **Mobile** | Hidden | — | Hamburger menu triggers overlay |
| **Tablet** | Collapsed | 64px | Icon-only, hover for label tooltip |
| **Desktop** | Expanded | 250px | Full labels visible |

### 5.4 Component Responsiveness

| Component | Mobile | Tablet | Desktop |
|-----------|--------|--------|---------|
| **Table** | Horizontal scroll | Horizontal scroll + collapse less important columns | Full columns |
| **Form** | Single column, full-width inputs | Single column or 2-column for simpler forms | 2-column layout |
| **Cards Grid** | 1 column | 2 columns | 3-4 columns |
| **Search Modal** | Full-screen | Centered, 90% width | Centered, 600px max |
| **Sidebar** | Overlay menu | Collapsed icons | Full expanded |

---

## 6. Icons & Visual Elements

### 6.1 Icon Library Recommendation

**Primary: Lucide React**

```bash
# Installation
npm install lucide-react
```

**Rationale:**
- Consistent stroke width (2px)
- Tree-shakeable (only import used icons)
- React-first
- MIT license
- Good coverage of DevOps-related icons

**Alternative Icons:**
- Heroicons (outline style available)
- Feather Icons
- Tabler Icons

### 6.2 Icon Sizes

```css
/* Icon sizes */
--icon-xs: 12px;   /* Inline with text */
--icon-sm: 16px;   /* Small buttons, badges */
--icon-md: 20px;   /* Default, toolbar */
--icon-lg: 24px;   /* Navigation, feature icons */
--icon-xl: 32px;   /* Empty state icons */
--icon-2xl: 48px;  /* Large empty states */
--icon-3xl: 64px;  /* Hero empty states */
```

### 6.3 Status Indicators

**Dot Indicators (8px):**

```
● OPEN        → #ef4444 (Red)
● INVESTIGATING → #f59e0b (Amber)
● RESOLVED    → #10b981 (Green)
```

**Implementation:**
```tsx
<span className="status-dot status-open" aria-hidden="true" />
```

### 6.4 Priority Indicators

**Icons + Colors:**

| Priority | Icon | Color | Example |
|----------|------|-------|---------|
| **Urgent** | Zap (⚡) | `#dc2626` | ⚡ URGENT |
| **Normal** | — (text only) | `#64748b` | ○ Normal |

**Implementation:**
```tsx
<span className="priority-badge priority-urgent">
  <ZapIcon className="icon-sm" />
  URGENT
</span>
```

### 6.5 Severity Indicators

**Icons + Colors:**

| Severity | Icon | Color | Badge |
|----------|------|-------|-------|
| **Critical** | AlertOctagon | `#dc2626` | 🔴 Critical |
| **High** | AlertTriangle | `#f97316` | 🟠 High |
| **Medium** | AlertCircle | `#eab308` | 🟡 Medium |
| **Low** | Info | `#22c55e` | 🟢 Low |

### 6.6 Similarity Indicator

**Visual representation of AI similarity scores:**

```
┌─────────────────────────┐
│ Similarity: 94%          │
│ ████████████████░░░░░   │  94% bar
│                         │
│ Similarity: 72%         │
│ ██████████████░░░░░░░░  │  72% bar
└─────────────────────────┘
```

**Implementation:**
- Progress bar with percentage
- Color gradient: low (gray) → high (accent/purple)
- Threshold markers for relevance levels

### 6.7 Empty State Illustrations

**Icons for Empty States:**
| Context | Lucide Icon | Alternative |
|---------|-------------|-------------|
| No incidents | `ClipboardList` | 📋 |
| No skills | `BookOpen` | 📚 |
| No search results | `SearchX` | 🔍 |
| No related items | `LinkOff` | 🔗 |
| Error state | `AlertCircle` | ⚠️ |

### 6.8 Loading States

**Spinner (for buttons):**
```tsx
<Loader2 className="animate-spin" />
```

**Skeleton lines:**
```tsx
<div className="skeleton" style={{ width: '60%' }} />
```

### 6.9 Common Icon Usage

| Context | Icon | Meaning |
|---------|------|---------|
| Add | `Plus` | Create new item |
| Edit | `Pencil` | Modify item |
| Delete | `Trash2` | Remove item |
| Search | `Search` | Search input / action |
| Filter | `Filter` | Filter panel |
| Sort | `ArrowUpDown` | Sort options |
| Back | `ArrowLeft` | Navigate back |
| Close | `X` | Close modal/dialog |
| External link | `ExternalLink` | Open in new tab |
| Copy | `Copy` | Copy to clipboard |
| Link | `Link` | Create link / copy link |
| Check | `Check` | Confirm / success |
| Warning | `AlertTriangle` | Warning / caution |
| Info | `Info` | Information |
| Settings | `Settings` | Settings menu |
| User | `User` | User profile |
| Calendar | `Calendar` | Date picker |
| Tag | `Tag` | Tags input |
| Command | `Command` | Keyboard shortcut |

---

## 7. Animation Guidelines

### 7.1 Transition Timing

```css
--transition-fast: 150ms ease;
--transition-normal: 200ms ease;
--transition-slow: 300ms ease;
--transition-spring: 400ms cubic-bezier(0.34, 1.56, 0.64, 1);
```

### 7.2 Common Animations

| Element | Animation | Duration |
|---------|-----------|----------|
| Button hover | Scale 1.02, shadow | 150ms |
| Card hover | Shadow elevation | 200ms |
| Modal open | Fade in + scale 0.95→1 | 200ms |
| Sidebar expand | Width 64px→250px | 200ms |
| Toast enter | Slide in from right | 300ms |
| Toast exit | Fade out | 150ms |
| Skeleton | Shimmer gradient | 1.5s infinite |

### 7.3 Accessibility

- Respect `prefers-reduced-motion`
- No flashing animations (>3 per second)
- Focus visible states instead of relying on hover

---

**End of Design Specifications**