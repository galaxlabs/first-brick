# Frappe UI Reference Notes

Reference inspected: `E:\dev\first-brick\frappe-version-16.zip`.

No extracted `frappe` directory was found under `E:\dev`, `E:\dev\first-brick`, or common nearby app folders during this pass. The local v16 archive was inspected directly, especially:

- `frappe/public/js/frappe/form`
- `frappe/public/js/frappe/list`
- `frappe/public/js/frappe/views`
- `frappe/public/js/frappe/ui`
- `frappe/desk`
- `frappe/core/doctype/doctype`

## Important UI Patterns Found

- Desk uses a persistent app shell with navigation, search, page actions, and workspace content.
- Pages separate navigation, page title/actions, main document content, and side context.
- Form views are tab-oriented and composed from metadata fields, sections, child tables, and toolbar actions.
- List views emphasize filters, grouped sidebar affordances, compact rows, bulk actions, and clear primary actions.
- DocType editing delegates field editing to a form builder surface while keeping the DocType form and permissions visible.

## Desk Shell Layout Ideas

- Light shell with subtle borders instead of a heavy dark sidebar.
- Search remains close to the top navigation.
- Sidebar should support grouped DocType navigation by module.
- Page title, breadcrumb, and sticky action area should make the current record obvious.
- Main editing work should happen inside one focused content card.

## Form Layout Ideas

- Use compact enterprise spacing, thin borders, and grouped form sections.
- Boolean settings work well as dense checkbox/toggle grids.
- Metadata tabs should separate general settings, fields, permissions, links, states, and advanced JSON.
- A right context panel can show validation, selected field details, and sync state without interrupting editing.

## List View Layout Ideas

- Group records by module in the left navigation.
- Show label first, technical name/table as secondary text.
- Keep search and refresh near the list.
- Use active-row highlighting instead of large visual treatments.

## Form Builder And DocField Editing Ideas

- Field rows should be compact cards with drag handles, labels, technical fieldnames, fieldtype badges, and status indicators.
- Selected field editing belongs beside the field list for fast iteration.
- Drag-and-drop reorder is useful, but up/down buttons are still needed as a fallback.
- Field properties should be grouped into basics, display flags, layout, and validation/advanced settings.
- Validation should surface duplicate fieldnames, missing field metadata, and table naming issues before save.

## What We Will Adapt

- App shell, sidebar, topbar, breadcrumb, page actions, and tabbed document editing.
- Frappe-like compact light theme with white cards, thin borders, blue primary actions, and restrained status badges.
- Field builder flow with row selection, metadata badges, drag/drop reorder, duplicate/delete, and a property editor.
- Right context panel with selected item properties, validation messages, and sync status.

## What We Will Not Copy

- No Frappe JavaScript, Vue bundles, SCSS, templates, or static assets are copied.
- No Frappe build tooling, package dependencies, Tailwind, Vue, React, or Vite are introduced.
- No Frappe server architecture, routing, permission engine, or migration behavior is ported.
- No Frappe assets are vendored into First Brick.
- No physical DocType table migration behavior is implemented in this chapter.
