# Incident Dashboard — Component List

**Version:** 1.0  
**Date:** 2026-05-02  
**Status:** Draft

---

## Table of Contents

1. [Layout Components](#1-layout-components)
2. [Incident Components](#2-incident-components)
3. [Search Components](#3-search-components)
4. [Skill Components](#4-skill-components)
5. [Common Components](#5-common-components)

---

## 1. Layout Components

### 1.1 Sidebar

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Primary navigation for the application |
| **Location** | Left side of layout, fixed position |

**Props:**

```typescript
interface SidebarProps {
  isCollapsed?: boolean;
  onToggle?: () => void;
  currentPath?: string;
}
```

**States:**

| State | Description | Visual |
|-------|-------------|--------|
| Expanded | Full width (250px) with labels | Icon + text for each item |
| Collapsed | Icon-only (64px) | Icon only, tooltip on hover |
| Mobile Hidden | Sidebar hidden | Hamburger menu in header |
| Mobile Overlay | Full-screen overlay | Icon + text, close button |

**Navigation Items:**
- Dashboard (Home icon) - default route
- Incidents (List icon) - incident list
- + New Incident (Plus icon) - quick add
- Search (Search icon) - opens search modal
- Skills (Book icon) - skill library
- + New Skill (Plus icon) - quick add

**Accessibility:**
- `role="navigation"` with `aria-label="Main navigation"`
- `aria-expanded` for collapsed state
- Keyboard: Tab through items, Enter to navigate
- Focus trap when mobile overlay is open

**Interaction Notes:**
- Click on collapsed icon: Tooltip appears after 300ms
- Click on toggle button: Animated expand/collapse (200ms)
- Active route: Left border accent + background highlight
- User section at bottom: Avatar + name + dropdown

---

### 1.2 Header

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Page context and global actions |
| **Location** | Top of content area, below sidebar |

**Props:**

```typescript
interface HeaderProps {
  title?: string;
  showSearch?: boolean;
  actions?: React.ReactNode;
  breadcrumbs?: BreadcrumbItem[];
}

interface BreadcrumbItem {
  label: string;
  href?: string;
}
```

**States:**
- Default: Title + actions visible
- With breadcrumbs: Breadcrumb trail above title
- Loading: Title skeleton

**Accessibility:**
- `aria-busy` during page transitions
- Back button has `aria-label="Go back"`

---

### 1.3 PageContainer

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Wrapper for page content with consistent padding and max-width |

**Props:**

```typescript
interface PageContainerProps {
  children: React.ReactNode;
  maxWidth?: 'sm' | 'md' | 'lg' | 'xl' | 'full';
  noPadding?: boolean;
}
```

**States:**
- Default: Centered, max-width 1400px, 24px padding
- Narrow: max-width 800px (for detail views)
- Full: No max-width, full viewport width

**Accessibility:**
- `role="main"` for main content area
- Skip link target for keyboard navigation

---

## 2. Incident Components

### 2.1 IncidentTable

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Display paginated list of incidents in table format |
| **Complexity** | Medium |
| **Custom** | Yes |

**Props:**

```typescript
interface IncidentTableProps {
  incidents: Incident[];
  isLoading?: boolean;
  sortColumn?: string;
  sortDirection?: 'asc' | 'desc';
  onSort?: (column: string, direction: 'asc' | 'desc') => void;
  onRowClick?: (incident: Incident) => void;
  onEdit?: (incident: Incident) => void;
  onDelete?: (incident: Incident) => void;
  pagination?: {
    page: number;
    pageSize: number;
    total: number;
    onPageChange: (page: number) => void;
  };
}
```

**States:**

| State | Description | Visual |
|-------|-------------|--------|
| Loading | Fetching data | 5 skeleton rows with shimmer |
| Empty | No incidents | EmptyState component |
| Data | Incidents displayed | Table with rows |
| Error | API failed | Error message + retry button |
| Filtered | With active filters | Filter chips above table |

**Columns:**
| Column | Width | Sortable | Content |
|--------|-------|----------|---------|
| Status | 80px | No | StatusBadge component |
| Title | flex | Yes | Truncated with tooltip |
| Timestamp | 140px | Yes | Relative time + full on hover |
| Priority | 100px | Yes | PriorityBadge component |
| Service | 120px | Yes | Service name |
| Tags | 150px | No | Tag components (max 3) |
| Actions | 80px | No | Edit, Delete buttons (on hover) |

**Responsive Behavior:**
- Mobile: Horizontal scroll container, sticky first column
- Tablet: Collapse Tags column
- Desktop: Full columns

**Accessibility:**
- `role="grid"` for table
- `aria-sort` on sortable headers
- Row click navigates to detail (or is a button)
- Loading announced with `aria-busy`

**Interaction Notes:**
- Hover on row: Subtle background, actions visible
- Click anywhere: Navigate to detail
- Sort click: Immediate visual feedback, re-sort after data fetch

---

### 2.2 IncidentCard

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Single incident display in card format (mobile/list) |
| **Complexity** | Low |
| **Custom** | No (use Card base) |

**Props:**

```typescript
interface IncidentCardProps {
  incident: Incident;
  onClick?: () => void;
  onEdit?: () => void;
  onDelete?: () => void;
  showActions?: boolean;
}
```

**States:**
- Default: All info visible
- Hover: Elevated shadow, actions visible
- Selected: Accent border
- Loading: Skeleton content

**Content Layout:**
```
┌─────────────────────────────────────┐
│ 🔴 ● OPEN           ⚡ URGENT       │ <- Status + Priority
├─────────────────────────────────────┤
│ API Pod Crash in Production         │ <- Title
│ May 1, 2026 at 14:32                │ <- Timestamp
│ k8s-prod                           │ <- Service
│ [k8s] [memory] [api]              │ <- Tags
└─────────────────────────────────────┘
```

**Accessibility:**
- Card is a button or has link
- Status announced on focus
- Keyboard: Tab to card, Enter to activate

---

### 2.3 IncidentForm

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Create and edit incidents |
| **Complexity** | High |
| **Custom** | Yes |

**Props:**

```typescript
interface IncidentFormProps {
  initialValues?: Partial<Incident>;
  onSubmit: (data: IncidentFormData) => Promise<void>;
  onCancel?: () => void;
  isLoading?: boolean;
}
```

**Form Data Structure:**

```typescript
interface IncidentFormData {
  timestamp: string;
  title: string;
  description: string;
  service: string;
  locationType?: 'kubernetes' | 'database' | 'other';
  cluster?: string;
  namespace?: string;
  project?: string;
  priority: 'urgent' | 'normal';
  status: 'open' | 'investigating' | 'resolved';
  severity?: 'critical' | 'high' | 'medium' | 'low';
  tags: string[];
  rootCause?: string;
  resolution?: string;
  resolvedAt?: string;
}
```

**States:**

| State | Description | Visual |
|-------|-------------|--------|
| Create | Empty form, required fields | Smart defaults (now, normal, open) |
| Edit | Pre-populated fields | Populated with incident data |
| Loading | Submit in progress | Button spinner, fields disabled |
| Error | Validation failed | Red borders + error messages |
| Success | Submitted | Redirect to detail or toast |

**Field Groups:**

| Group | Fields | Default State |
|-------|--------|---------------|
| Basic Info | timestamp, title, description | Required |
| Location | service, locationType, (cluster+namespace) OR project | Required, conditional |
| Classification | priority, status, severity | Required, smart defaults |
| Tags | tags | Required, empty array |
| Advanced | rootCause, resolution, resolvedAt | Optional, collapsed |

**Validation Rules:**

| Field | Rules | Error Message |
|-------|-------|---------------|
| title | Required, 1-255 chars | "Title is required" / "Title must be less than 255 characters" |
| description | Required, min 10 chars | "Description is required" / "Description must be at least 10 characters" |
| service | Required, 1-100 chars | "Service is required" |
| timestamp | Required, valid datetime | "Please enter a valid timestamp" |
| tags | Optional, comma-separated | (auto-trim whitespace) |

**Accessibility:**
- Required fields marked with `aria-required`
- Error messages linked with `aria-describedby`
- Focus first error field on submit
- Tab order follows visual layout

**Interaction Notes:**
- Location Type change: Smooth transition of conditional fields
- Advanced section: Smooth expand/collapse (200ms)
- Tags input: Enter/comma to add, backspace to remove
- Status → resolved: Prompt for resolution before submit

---

### 2.4 IncidentDetail

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Full incident view with all details |
| **Complexity** | Medium |
| **Custom** | Yes |

**Props:**

```typescript
interface IncidentDetailProps {
  incident: Incident;
  linkedSkills: Skill[];
  relatedIncidents: RelatedIncident[];
  onEdit?: () => void;
  onDelete?: () => void;
  onCreateSkill?: () => void;
  onLinkSkill?: () => void;
  onUnlinkSkill?: (skillId: string) => void;
  onDismissSuggestion?: () => void;
  showSkillSuggestion?: boolean;
}
```

**Sections:**

| Section | Content | Collapsible |
|---------|---------|-------------|
| Header | Title, Status, Priority, Timestamp | No |
| Details | Service, Location, Severity, User | No |
| Description | Full description | No |
| Tags | Tag components | No |
| Root Cause | Root cause text | Yes (if empty) |
| Resolution | Resolution text | Yes (if empty) |
| Skill Suggestion | AI prompt banner | Yes |
| Linked Skills | Skill cards | Yes (if empty) |
| Related Incidents | Related incident cards | Yes (if empty) |

**States:**
- Default: All sections visible
- Loading: Section skeletons
- Error: Error message + retry

**Accessibility:**
- Heading hierarchy (h1 for title, h2 for sections)
- Links to related items are proper `<a>` tags
- Status changes announced

---

### 2.5 IncidentStatusBadge

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Display incident status |
| **Complexity** | Low |
| **Custom** | No |

**Props:**

```typescript
interface StatusBadgeProps {
  status: 'open' | 'investigating' | 'resolved';
  size?: 'sm' | 'md';
  showDot?: boolean;
}
```

**Variants:**

| Status | Color | Dot | Text |
|--------|-------|-----|------|
| open | `--status-open` | Red circle | "OPEN" |
| investigating | `--status-investigating` | Amber circle | "INVESTIGATING" |
| resolved | `--status-resolved` | Green circle | "RESOLVED" |

**Accessibility:**
- `role="status"` with `aria-label="Status: [status]"`
- Not color-only: text and/or icon present

---

### 2.6 IncidentPriorityBadge

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Display incident priority |
| **Complexity** | Low |
| **Custom** | No |

**Props:**

```typescript
interface PriorityBadgeProps {
  priority: 'urgent' | 'normal';
  size?: 'sm' | 'md';
}
```

**Variants:**

| Priority | Icon | Color | Text |
|---------|------|-------|------|
| urgent | Zap | `--priority-urgent` | "URGENT" |
| normal | — | `--priority-normal` | "Normal" |

**Accessibility:**
- Icon + text combination
- `aria-label="Priority: [priority]"`

---

## 3. Search Components

### 3.1 SearchModal

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Command palette style global search |
| **Complexity** | High |
| **Custom** | Yes |

**Props:**

```typescript
interface SearchModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSelect: (result: SearchResult) => void;
}
```

**States:**

| State | Description | Visual |
|-------|-------------|--------|
| Closed | Modal hidden | Not rendered |
| Open Empty | Modal open, no query | Recent searches, suggestions |
| Typing | Query entered | Live results loading |
| Results | Results displayed | Categorized results |
| No Results | Query, no matches | "No results" message |
| Error | Search failed | Error message |

**Layout:**

```
┌─────────────────────────────────────────────────────┐
│  🔍  Search incidents, skills...           Esc     │
├─────────────────────────────────────────────────────┤
│  [All] [Incidents] [Skills]    Filters: [Service ▾]│
├─────────────────────────────────────────────────────┤
│  FULL-TEXT MATCHES (5)                             │
│  ┌───────────────────────────────────────────────┐ │
│  │ Result card with title, preview, metadata     │ │
│  └───────────────────────────────────────────────┘ │
│  ┌───────────────────────────────────────────────┘ │
│  │ ...                                           │ │
│  └─────────────────────────────────────────────────┘
│  SEMANTIC MATCHES (3)                              │
│  ...                                               │
├─────────────────────────────────────────────────────┤
│  ↑↓ Navigate  Enter Select  Esc Close              │
└─────────────────────────────────────────────────────┘
```

**Keyboard Navigation:**
| Key | Action |
|-----|--------|
| `Cmd+K` | Open modal |
| `Esc` | Close modal |
| `↑` | Previous result |
| `↓` | Next result |
| `Enter` | Select focused result |
| `Tab` | Switch category tab |

**Accessibility:**
- `role="dialog"` with `aria-modal="true"`
- `role="combobox"` for input
- Live region for result count: "5 results found"
- Focus trap inside modal
- Focus restored to trigger element on close

---

### 3.2 SearchResults

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Display unified search results |
| **Complexity** | High |
| **Custom** | Yes |

**Props:**

```typescript
interface SearchResultsProps {
  query: string;
  results: {
    fullText: SearchResult[];
    semantic: SearchResult[];
    graph: SearchResult[];
  };
  isLoading?: boolean;
  activeTab?: 'all' | 'incidents' | 'skills';
  onResultClick?: (result: SearchResult) => void;
  filters?: FilterState;
  onFilterChange?: (filters: FilterState) => void;
}
```

**States:**
- Loading: Spinner + skeleton results
- Data: Categorized results with tabs
- Empty: "No results" state
- Error: Error message + retry

**Tab Structure:**
| Tab | Content | Count Badge |
|-----|---------|-------------|
| All | Merged and ranked | Total count |
| Incidents | Incident results only | Incidents count |
| Skills | Skill results only | Skills count |

**Result Display:**
- Grouped by source type
- Collapsible sections
- Similarity score for semantic results
- Connection path for graph results

**Accessibility:**
- Tabs have `aria-controls` linking to sections
- Results announced with live region
- Keyboard: Arrow keys between tabs

---

### 3.3 SearchResultItem

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Single search result card |
| **Complexity** | Medium |
| **Custom** | Yes |

**Props:**

```typescript
interface SearchResultItemProps {
  result: SearchResult;
  type: 'incident' | 'skill';
  matchType?: 'fulltext' | 'semantic' | 'graph';
  similarityScore?: number;
  onClick?: () => void;
  isFocused?: boolean;
}
```

**Layout:**

```
┌─────────────────────────────────────────────────────┐
│ [Status] Title with **highlighted** matches        │
│ Description preview text truncated to 100 chars... │
│                                                     │
│ 🏷️ tag1, tag2   📅 May 1, 2026   📊 94% match     │
│                                         🔗 2 related│
└─────────────────────────────────────────────────────┘
```

**Variants:**
| Type | Icon | Additional Content |
|------|------|---------------------|
| incident | Status dot | Priority badge, service |
| skill | Book icon | Preview text |

**Match Type Indicators:**
| Type | Visual |
|------|--------|
| fulltext | 🔤 Text badge |
| semantic | 🧠 AI badge + similarity % |
| graph | 🔗 Related badge + count |

**Accessibility:**
- Link element
- Title is the link text
- Match type announced: "Full-text match"
- Similarity percentage: "94% similar"

---

### 3.4 SearchFilters

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Filter controls for search |
| **Complexity** | Medium |
| **Custom** | No (base filter components) |

**Props:**

```typescript
interface SearchFiltersProps {
  filters: FilterState;
  onChange: (filters: FilterState) => void;
  services?: string[];
  dateRange?: { start: string; end: string };
}

interface FilterState {
  status?: string[];
  priority?: string[];
  service?: string[];
  tags?: string[];
  dateRange?: {
    start: string;
    end: string;
  };
}
```

**Filter Components:**
- Multi-select dropdowns
- Date range picker
- Tag filter with chips
- "Clear all" button

**States:**
- Default: Collapsed panel
- Expanded: All filter controls visible
- Active: Filter count badge on toggle button
- Loading: Disabled during search

---

## 4. Skill Components

### 4.1 SkillCard

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Display skill in grid/list view |
| **Complexity** | Low |
| **Custom** | No (Card base) |

**Props:**

```typescript
interface SkillCardProps {
  skill: Skill;
  onClick?: () => void;
  onEdit?: () => void;
  onDelete?: () => void;
}
```

**Layout:**

```
┌───────────────────────────────────────┐
│ 📖 Kubernetes OOM Fix                │
│ ───────────────────────────────────  │
│ Step-by-step guide for debugging     │
│ OOM issues in k8s pods...            │
│                                       │
│ 🏷️ k8s, memory                       │
│ Updated: May 1, 2026                  │
└───────────────────────────────────────┘
```

**States:**
- Default: Full content visible
- Hover: Elevated shadow, actions visible
- Loading: Skeleton content

---

### 4.2 SkillEditor

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Markdown editor for skills |
| **Complexity** | High |
| **Custom** | Yes |

**Props:**

```typescript
interface SkillEditorProps {
  initialValues?: Partial<Skill>;
  onSubmit: (data: SkillFormData) => Promise<void>;
  onCancel?: () => void;
  onSaveDraft?: () => void;
  isLoading?: boolean;
}
```

**Form Data Structure:**

```typescript
interface SkillFormData {
  title: string;
  content: string;
  tags: string[];
}
```

**States:**

| State | Description | Visual |
|-------|-------------|--------|
| Create | Empty editor | Template suggestions visible |
| Edit | Pre-populated | Existing content |
| Preview | Rendered markdown | Side-by-side or tabbed |
| Loading | Saving | Disabled inputs, spinner |
| Error | Save failed | Error message |

**Layout (Desktop):**

```
┌────────────────────────────────────────────────────────────────┐
│  New Skill                        [Preview] [Save] [Cancel]  │
├────────────────────────────────────────────────────────────────┤
│  Title*                                                     │
│  ┌────────────────────────────────────────────────────────┐   │
│  │ Resolution for: API Pod Crash                         │   │
│  └────────────────────────────────────────────────────────┘   │
│                                                                │
│  Tags                                                         │
│  ┌────────────────────────────────────────────────────────┐   │
│  │ k8s, memory, api                                      │   │
│  └────────────────────────────────────────────────────────┘   │
│                                                                │
│  ┌─────────────────────────┬────────────────────────────────┐ │
│  │ EDITOR                  │ PREVIEW                        │ │
│  │                         │                                │ │
│  │ # Problem              │ Problem                        │ │
│  │                         │ ──────────────────            │ │
│  │ API pods crashed...     │ **Bold** and *italic*         │ │
│  │                         │                                │ │
│  │ ## Symptoms            │ ## Heading                     │ │
│  │                         │                                │ │
│  │ - OOMKilled errors     │ - List item                   │ │
│  │                         │                                │ │
│  └─────────────────────────┴────────────────────────────────┘ │
│                                                                │
│  [B] [I] [H1] [H2] [•] [1.] [🔗] [`] [```] [?]               │
│                                                                │
│  💡 Tip: Start with Problem, Symptoms, Root Cause, Resolution │
└────────────────────────────────────────────────────────────────┘
```

**Toolbar Actions:**
| Button | Action | Shortcut |
|--------|--------|----------|
| B | Bold | Ctrl+B |
| I | Italic | Ctrl+I |
| H1 | Heading 1 | Ctrl+1 |
| H2 | Heading 2 | Ctrl+2 |
| • | Unordered list | Ctrl+U |
| 1. | Ordered list | Ctrl+O |
| 🔗 | Insert link | Ctrl+K |
| ` | Inline code | Ctrl+E |
| ``` | Code block | Ctrl+Shift+C |
| ? | Help / Cheatsheet | — |

**Accessibility:**
- Toolbar buttons have `aria-label`
- Preview tab has `aria-controls`
- Tab order: Title → Tags → Editor → Toolbar → Actions

**Interaction Notes:**
- Tab toggle between Edit/Preview on mobile
- Auto-save draft every 30 seconds (optional)
- Unsaved changes warning on navigation

---

### 4.3 SkillDetail

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Full skill view with content and linked incidents |
| **Complexity** | Medium |
| **Custom** | Yes |

**Props:**

```typescript
interface SkillDetailProps {
  skill: Skill;
  linkedIncidents: Incident[];
  onEdit?: () => void;
  onDelete?: () => void;
}
```

**Sections:**

| Section | Content |
|---------|---------|
| Header | Title, tags, created date |
| Content | Rendered markdown |
| Linked Incidents | Incident cards |

**States:**
- Default: All sections visible
- Loading: Section skeletons
- Error: Error message + retry

---

### 4.4 SkillSuggestion

| Attribute | Description |
|-----------|-------------|
| **Purpose** | AI prompt for creating skill from incident |
| **Complexity** | Medium |
| **Custom** | Yes |

**Props:**

```typescript
interface SkillSuggestionProps {
  incidentTitle: string;
  onCreateSkill?: () => void;
  onDismiss?: () => void;
  isDismissed?: boolean;
}
```

**States:**
- Visible: Banner with prompt
- Dismissed: Not rendered
- Loading: Button loading state

**Layout:**

```
┌────────────────────────────────────────────────────────────────┐
│ 💡 This incident has a detailed resolution. Consider creating │
│    a skill to help others in the future?                      │
│                                                                │
│           [Create Skill]              [Dismiss]              │
└────────────────────────────────────────────────────────────────┘
```

**Accessibility:**
- `role="status"` for suggestion
- `aria-live="polite"` for dismissal

---

## 5. Common Components

### 5.1 Button

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Interactive button for actions |
| **Complexity** | Low |
| **Custom** | No |

**Variants:**
| Variant | Use Case |
|---------|----------|
| primary | Main actions (Save, Submit) |
| secondary | Secondary actions (Cancel) |
| ghost | Tertiary actions, icon buttons |
| destructive | Delete actions |
| link | Inline text links |

**Sizes:** sm (32px), md (40px), lg (48px)

**States:**
| State | Visual |
|-------|--------|
| Default | Full color |
| Hover | Darker color |
| Active | Even darker + pressed effect |
| Disabled | 50% opacity, cursor not-allowed |
| Loading | Spinner + disabled |

**Accessibility:**
- `type` attribute (button/submit/reset)
- `aria-disabled` when disabled
- `aria-busy` when loading
- Focus ring visible

---

### 5.2 Input

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Text input field |
| **Complexity** | Low |
| **Custom** | No |

**Variants:**
| Type | Use Case |
|------|----------|
| text | Single line text |
| email | Email input |
| password | Password input (with toggle) |
| search | Search input with icon |
| textarea | Multi-line text |

**States:**
| State | Visual |
|-------|--------|
| Default | Gray border |
| Hover | Darker border |
| Focus | Blue border + ring |
| Error | Red border + message |
| Disabled | Gray background, muted text |

**Props:**

```typescript
interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  helperText?: string;
  leftIcon?: React.ReactNode;
  rightIcon?: React.ReactNode;
}
```

**Accessibility:**
- Label associated with `htmlFor`/`id`
- Error linked with `aria-describedby`
- `aria-invalid` on error state

---

### 5.3 Select

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Dropdown selection |
| **Complexity** | Low |
| **Custom** | No (use base Select) |

**Props:**

```typescript
interface SelectProps {
  options: SelectOption[];
  value?: string;
  onChange?: (value: string) => void;
  placeholder?: string;
  label?: string;
  error?: string;
  disabled?: boolean;
}

interface SelectOption {
  value: string;
  label: string;
  disabled?: boolean;
}
```

**States:** Same as Input

**Accessibility:**
- `role="listbox"`
- `aria-expanded` for open state
- Keyboard navigation with arrow keys

---

### 5.4 TagInput

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Multi-value tag input |
| **Complexity** | Medium |
| **Custom** | Yes |

**Props:**

```typescript
interface TagInputProps {
  value: string[];
  onChange: (tags: string[]) => void;
  placeholder?: string;
  suggestions?: string[];
  maxTags?: number;
}
```

**Behavior:**
| Action | Result |
|--------|--------|
| Type + Enter | Add tag |
| Type + Comma | Add tag |
| Click suggestion | Add tag |
| Click tag × | Remove tag |
| Backspace (empty) | Remove last tag |

**States:**
| State | Visual |
|-------|--------|
| Empty | Placeholder text |
| Filled | Tags displayed as chips |
| Max reached | Input disabled, "Maximum tags" |
| Suggestions | Dropdown with suggestions |

**Accessibility:**
- Container has `role="list"` with `aria-label="Tags"`
- Each tag has `aria-label="Remove [tag]"`
- Input has `aria-describedby` for help text

---

### 5.5 Badge

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Status and count indicators |
| **Complexity** | Low |
| **Custom** | No |

**Variants:**
| Type | Style |
|------|-------|
| status | Colored pill with text |
| priority | Icon + colored text |
| count | Number in circle |
| tag | Rounded rectangle |

**Props:**

```typescript
interface BadgeProps {
  children: React.ReactNode;
  variant?: 'default' | 'success' | 'warning' | 'error' | 'outline';
  size?: 'sm' | 'md';
}
```

---

### 5.6 Modal

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Overlay dialog |
| **Complexity** | Low |
| **Custom** | No |

**Props:**

```typescript
interface ModalProps {
  isOpen: boolean;
  onClose: () => void;
  title?: string;
  description?: string;
  children: React.ReactNode;
  footer?: React.ReactNode;
  size?: 'sm' | 'md' | 'lg';
}
```

**Sizes:**
| Size | Max Width |
|------|-----------|
| sm | 400px |
| md | 500px |
| lg | 640px |

**States:**
| State | Behavior |
|-------|----------|
| Open | Backdrop visible, modal centered |
| Closed | Not rendered |
| Loading | Footer buttons disabled |

**Accessibility:**
- `role="dialog"` with `aria-modal="true"`
- `aria-labelledby` for title
- Focus trap inside
- Esc to close

---

### 5.7 ConfirmDialog

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Delete/action confirmation |
| **Complexity** | Low |
| **Custom** | No |

**Props:**

```typescript
interface ConfirmDialogProps {
  isOpen: boolean;
  onConfirm: () => void;
  onCancel: () => void;
  title: string;
  message: string;
  confirmText?: string;
  cancelText?: string;
  variant?: 'default' | 'destructive';
  isLoading?: boolean;
}
```

**Layout:**

```
┌────────────────────────────────────────────────┐
│  ⚠️  Confirm Action                           │
│ ────────────────────────────────────────────── │
│                                                │
│  Are you sure you want to delete               │
│  "API Pod Crash in Production"?                │
│                                                │
│  This action cannot be undone.                 │
│                                                │
│ ────────────────────────────────────────────── │
│                     [Cancel]  [Delete]         │
└────────────────────────────────────────────────┘
```

**Accessibility:**
- `role="alertdialog"`
- Focus on cancel button (safe action)
- Confirm button focusable after cancel

---

### 5.8 Toast

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Notification messages |
| **Complexity** | Low |
| **Custom** | No |

**Variants:**
| Type | Icon | Color | Use Case |
|------|------|-------|----------|
| success | Check | Green | "Saved successfully" |
| error | X | Red | "Failed to save" |
| warning | AlertTriangle | Amber | "Unsaved changes" |
| info | Info | Blue | "Skill suggestion" |

**Props:**

```typescript
interface ToastProps {
  id: string;
  type: 'success' | 'error' | 'warning' | 'info';
  title: string;
  description?: string;
  duration?: number;
  action?: {
    label: string;
    onClick: () => void;
  };
  onClose: () => void;
}
```

**Behavior:**
- Auto-dismiss after 5 seconds (configurable)
- Manual dismiss with X button
- Stack up to 3 toasts
- Pause timer on hover

**Accessibility:**
- `role="alert"` for errors
- `role="status"` for info
- `aria-live="polite"`

---

### 5.9 EmptyState

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Empty content placeholder |
| **Complexity** | Low |
| **Custom** | Yes |

**Props:**

```typescript
interface EmptyStateProps {
  icon?: React.ReactNode;
  title: string;
  description?: string;
  action?: {
    label: string;
    onClick: () => void;
  };
  secondaryAction?: {
    label: string;
    onClick: () => void;
  };
}
```

**Variants:**

| Context | Icon | Title | Description |
|---------|------|-------|-------------|
| No incidents | ClipboardList | "No incidents yet" | "Add your first incident..." |
| No skills | BookOpen | "No skills yet" | "Create skills from resolved..." |
| No results | SearchX | "No results found" | "Try different search terms..." |
| Error | AlertCircle | "Something went wrong" | "Please try again..." |

**Accessibility:**
- Icon has `aria-hidden="true"`
- Title is heading level 3
- Actions are proper buttons

---

### 5.10 Skeleton

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Loading placeholder |
| **Complexity** | Medium |
| **Custom** | No |

**Variants:**

| Shape | Use Case |
|-------|----------|
| text | Single line of text |
| title | Section heading |
| avatar | User/avatar placeholder |
| card | Card content |
| table-row | Table row |
| button | Button placeholder |

**Props:**

```typescript
interface SkeletonProps {
  variant?: 'text' | 'title' | 'avatar' | 'card' | 'button' | 'custom';
  width?: string | number;
  height?: string | number;
  className?: string;
}
```

**Animation:**
- Shimmer effect: linear-gradient animating left-to-right
- Duration: 1.5s infinite
- Respect `prefers-reduced-motion`

---

### 5.11 FilterPanel

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Collapsible filter controls |
| **Complexity** | Medium |
| **Custom** | Yes |

**Props:**

```typescript
interface FilterPanelProps {
  filters: FilterState;
  onChange: (filters: FilterState) => void;
  options: {
    services?: string[];
    statuses?: string[];
    priorities?: string[];
    tags?: string[];
  };
  onClear: () => void;
  activeCount?: number;
}
```

**States:**
| State | Visual |
|-------|--------|
| Collapsed | Toggle button with count badge |
| Expanded | All filter controls visible |
| Active | Chips showing selected filters |

**Accessibility:**
- Toggle button has `aria-expanded`
- Active filters announced
- Clear all button labeled

---

### 5.12 RelatedIncidents

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Display related incidents from graph search |
| **Complexity** | Medium |
| **Custom** | Yes |

**Props:**

```typescript
interface RelatedIncidentsProps {
  incidents: RelatedIncident[];
  isLoading?: boolean;
  onIncidentClick?: (incident: Incident) => void;
}
```

**RelatedIncident Type:**

```typescript
interface RelatedIncident extends Incident {
  similarityScore?: number;
  connectionType?: 'fulltext' | 'semantic' | 'graph';
  connectionPath?: string;
}
```

**States:**
- Loading: 3 skeleton cards
- Data: Cards with similarity scores
- Empty: "No related incidents" message

---

### 5.13 LinkedSkills

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Display skills linked to an incident |
| **Complexity** | Low |
| **Custom** | No |

**Props:**

```typescript
interface LinkedSkillsProps {
  skills: Skill[];
  isLoading?: boolean;
  onSkillClick?: (skill: Skill) => void;
  onUnlink?: (skillId: string) => void;
  onLinkNew?: () => void;
}
```

**States:**
- Loading: 2 skeleton cards
- Data: Skill cards with unlink button
- Empty: "No linked skills" + "Link Skill" button

**Accessibility:**
- Each skill is a link
- Unlink has confirmation

---

### 5.14 Pagination

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Page navigation controls |
| **Complexity** | Low |
| **Custom** | No |

**Props:**

```typescript
interface PaginationProps {
  page: number;
  pageSize: number;
  total: number;
  onPageChange: (page: number) => void;
  showFirstLast?: boolean;
  maxVisible?: number;
}
```

**Display:**
```
Showing 1-20 of 247 incidents    [<] [1] [2] [3] ... [13] [>]
```

**States:**
- Default: Shows current range
- Single page: Pagination hidden
- Loading: Disabled buttons

**Accessibility:**
- Current page: `aria-current="page"`
- Navigate buttons labeled

---

### 5.15 LoadingSpinner

| Attribute | Description |
|-----------|-------------|
| **Purpose** | Loading indicator |
| **Complexity** | Low |
| **Custom** | No |

**Props:**

```typescript
interface LoadingSpinnerProps {
  size?: 'sm' | 'md' | 'lg';
  label?: string;
}
```

**Sizes:**
| Size | Dimension | Use Case |
|------|-----------|----------|
| sm | 16px | Inline, buttons |
| md | 20px | Default, cards |
| lg | 40px | Page-level |

**Accessibility:**
- `role="status"`
- `aria-label="Loading"` or custom label

---

## Component Complexity Summary

| Complexity | Count | Components |
|------------|-------|------------|
| **Low** | 10 | Button, Input, Select, Badge, Modal, Toast, Pagination, Skeleton, LinkedSkills, EmptyState |
| **Medium** | 7 | IncidentTable, FilterPanel, TagInput, RelatedIncidents, SearchFilters, SearchResultItem, SkillSuggestion |
| **High** | 3 | SearchModal, IncidentForm, SkillEditor |

---

## Implementation Notes

### Base Components (shadcn/ui)
The following components should be used as-is or with minimal customization:
- Button
- Input
- Textarea
- Select
- Badge
- Dialog/Modal
- Dropdown Menu
- Command (for search)
- Skeleton
- Toast (Sonner)

### Custom Components
These components need full implementation based on wireframes:
- Sidebar (with collapse animation)
- SearchModal (command palette style)
- IncidentForm (with complex conditional fields)
- IncidentTable (with sorting and actions)
- SkillEditor (markdown with preview)
- EmptyState (reusable with icon, title, description, action)

---

**End of Component List**