# progas-wms-be — Agent Notes

Backend API for Progas WMS (cylinder gas warehouse management). Go 1.26, Fiber v3, GORM/MySQL.

## Project rules (read before coding)

The authoritative coding standards live in `.clinerules/` (Cline reads this directory natively).
They are mirrored under `.agents/` for other AI agents/tools:

- `.clinerules/coding.md` — Coding standards (layering, naming, errors, DTOs, models, enums, constants, transactions).
- `.clinerules/testing.md` — Test requirements (what to test, patterns, definition of done).
- `.clinerules/architecture.md` — Structural decisions (layering, wiring, auth/RBAC, DB, domain invariants, extension checklist).
- `.clinerules/ponytail.md` — Scope discipline: smallest complete change, no unrequested code, one small test for new non-trivial logic.
- `.clinerules/caveman.md` — Reply style: ultra-compressed caveman phrasing in prose; code blocks stay unchanged.

When adding or modifying code, follow these rules. When you change a rule, edit the file in `.clinerules/` (the `.agents/` copies are symlinks to it).

**Read `../progas-docs/` before making non-trivial changes.** It contains the full architecture, module inventory, and business flow so you don't need to explore this entire codebase to get oriented:

- `../progas-docs/01-architecture.md` — layering (handler → usecase → repository → model), transaction pattern, RBAC, auth
- `../progas-docs/02-modules-api.md` — every module, model fields, and API endpoint with required permission
- `../progas-docs/03-business-flow.md` — current (as-is) business flow, including the cylinder status lifecycle
- `../progas-docs/04-roadmap.md` — planned PO → SO → DO → Trip flow (NOT yet implemented)

## Critical facts (avoid re-deriving these by exploring)

- Sales flow today: Delivery Order (DO) is created directly from a list of cylinder barcodes — there is NO Purchase Order or Sales Order yet. Don't assume PO/SO models exist.
- Multi-table mutations use `helper.TxManager` (explicit transaction, manual `tx.Rollback()` on every early return, `tx.Commit()` at the end).
- Every write usecase logs to `AuditLogRepository` after commit succeeds (best-effort, outside the transaction).
- Permissions are enforced **per route** in `server/routes.go` via `constant.Perm*` keys (`middleware.Authorize(rbacRepo, constant.PermX)` passed to the route, never as `Group("", …)` middleware — an empty-prefix group leaks the guard onto every later route) — a new endpoint needs a new permission key plus an RBAC seed entry.
- Cylinder status is the core domain invariant: `EMPTY → READY_TO_FILL → FILLED → READY → IN_TRANSIT → OUTSTANDING → EMPTY` (loop), with `MAINTENANCE`/`LOST`/`WRITE_OFF` as side states.

## Business flow changes

Any change to sales, delivery, or cylinder-status business logic MUST be reflected in `../progas-docs/03-business-flow.md` and logged in `../progas-docs/CHANGELOG.md`.

<!-- antislop:start -->
## antislop
For UI, copy, people, mobile layout, code comments, or a pixel clone from a reference, read these installed skill files directly (use these paths even if a same-named global skill exists):
- Core filter, UI, copy, or code comments: `antislop`: `.agents/skills/antislop/SKILL.md`
- UI / visual: `antislop-ui`: `.agents/skills/antislop-ui/SKILL.md`
- Copy & text: `antislop-copywriting`: `.agents/skills/antislop-copywriting/SKILL.md`
- People: `antislop-human`: `.agents/skills/antislop-human/SKILL.md`
- Mobile / responsive: `antislop-layoutmobile`: `.agents/skills/antislop-layoutmobile/SKILL.md`
- Code comments: `antislop-code`: `.agents/skills/antislop-code/SKILL.md`
- Pixel clone or measured design spec: `antislop-pixel`: `.agents/skills/antislop-pixel/SKILL.md`
Before starting UI, web, copy, or code comment work, follow the core's "Two Usage Modes" section in strict order: explicit session instruction first, then global preference, then ask. A session instruction always wins. For a resolved mode, say `antislop active: <mode> (session override).` or `antislop active: <mode> (global preference).` once before presenting findings or making edits, using the actual mode and source. Acknowledging the user's request without naming the source does not replace this notice. For a task with no UI, copy, interface, or comment surface, do not load or apply antislop and do not ask the mode question.
Only an explicit choice of antislop during or after selects a session mode. A request to review, audit, or avoid file edits does not select a mode; read the global preference in that case. Another skill's mode does not select antislop's mode.
If the mode is unresolved, ask during/after and end the response; wait for the answer before any UI review, planning, or concept. For read-only tasks, put the active-mode notice only at the start of the final answer, never in progress messages. For editing tasks, announce before the first edit and omit it from the final answer.
To update antislop later: `npx antislop-ai --update`, or run `npx antislop-ai` and pick Overwrite them.
<!-- antislop:end -->
