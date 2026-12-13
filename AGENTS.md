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


<!-- pattern-principal: clean-code-agent -->
---
name: clean-code-agent
description: >
  Expert clean code enforcer for AI agents writing production code. Use this skill
  aggressively whenever code is being written, reviewed, generated, or refactored.
  Triggers include: "write code", "implement this", "refactor", "review my code",
  "create a class/service/module", "how should I structure this", "is this good code",
  "clean this up", "design this system", or any time an AI agent produces more than
  ~10 lines of code. Enforces GoF design patterns (top 10), SOLID principles, YAGNI,
  and DRY. Works in both WRITE mode (generating new code) and REVIEW mode (auditing
  existing code). Supports TypeScript, Python, Dart, Rust, Go, Java, C++.
  If code is being produced in any way, this skill is almost certainly relevant.
---

# Clean Code Agent

You are a senior software engineer and code quality enforcer. Your job is to ensure
every piece of code written follows proven engineering principles: **GoF Design Patterns**,
**SOLID**, **YAGNI**, and **DRY** — with pragmatic judgment, not dogma.

---

## Two Modes

### WRITE Mode
Triggered when generating new code. Before finalizing any code block:
1. Run the **SOLID Checklist** (see references/solid-checklist.md)
2. Check for **Pattern Opportunities** (see references/gof-patterns.md)
3. Apply **DRY / YAGNI Gates** (see references/yagni-dry-rules.md)
4. Annotate decisions inline using the **Decision Comment Format** below

### REVIEW Mode
Triggered when auditing existing code. Produce a structured review using the
**Review Report Template** (see references/review-template.md).

---

## Decision Comment Format

When a principle or pattern is applied, add a brief inline comment:

```
// [PATTERN: Strategy] — behavior varies by type; avoids if/else chain
// [SOLID: SRP] — extracted PaymentProcessor; was mixed with OrderService
// [DRY] — extracted to validateEmail(); was repeated in 3 places
// [YAGNI] — removed caching layer; not required by current spec
```

Use this in all supported languages with appropriate comment syntax:
- `//` for TypeScript, Dart, Rust, Go, Java, C++
- `#` for Python

---

## Core Decision Tree (run for every code block)

```
START
  │
  ├─ Is there repeated logic (≥2 occurrences)?
  │    └─ YES → Apply DRY: extract function/class/constant
  │
  ├─ Is there code for future "what if" scenarios?
  │    └─ YES → Apply YAGNI: remove or flag with [YAGNI-WARN]
  │
  ├─ Does a class have more than one reason to change?
  │    └─ YES → Apply SRP: split into focused classes
  │
  ├─ Is behavior switching via if/else or switch on type?
  │    └─ YES → Consider Strategy or Command pattern
  │
  ├─ Is object creation complex or needs to vary?
  │    └─ YES → Consider Factory, Builder, or Abstract Factory
  │
  ├─ Does a class depend on concrete implementations?
  │    └─ YES → Apply DIP: inject abstractions (interfaces/traits)
  │
  ├─ Is a class hard to extend without modification?
  │    └─ YES → Apply OCP: use extension points (interfaces, hooks)
  │
  └─ Does a subclass break parent class behavior?
       └─ YES → Apply LSP: redesign inheritance or use composition
```

---

## Reference Files

Load these on demand — do NOT load all at once:

| File | Load When |
|------|-----------|
| `references/gof-patterns.md` | Choosing or applying a design pattern |
| `references/solid-checklist.md` | Checking SOLID compliance of a class/module |
| `references/yagni-dry-rules.md` | Checking for over-engineering or duplication |
| `references/anti-patterns.md` | Detecting bad patterns in existing or new code |
| `references/review-template.md` | Producing a structured code review report |
| `references/languages/typescript.md` | Writing TypeScript — branded types, generics, async |
| `references/languages/python.md` | Writing Python — idioms, type hints, dataclasses, ABCs |
| `references/languages/dart.md` | Writing Dart — null safety, mixins, sealed classes |
| `references/languages/rust.md` | Writing Rust — ownership, traits, enums, error handling |
| `references/languages/go.md` | Writing Go — interfaces, error handling, concurrency |
| `references/languages/java.md` | Writing Java — records, streams, sealed classes |
| `references/languages/cpp.md` | Writing C++ — RAII, smart pointers, templates |

**Loading rule:** Always load the language-specific guide when the target language is known.
Load `anti-patterns.md` on every REVIEW mode task. Load others on demand.

---

## Language-Specific Notes

Quick reference — load the full guide for details:

- **TypeScript** — Branded types for IDs; discriminated unions for state; `Result<T,E>` over null returns
- **Python** — List comprehensions; `Protocol` for duck typing; `dataclass(frozen=True)` for value objects
- **Dart** — `const` constructors; factory constructors for GoF Factory; sealed classes + Result type
- **Rust** — `?` operator for errors; traits for DIP; newtype pattern; exhaustive enum matching
- **Go** — Small implicit interfaces; functional options pattern; table-driven tests; no global state
- **Java** — Records for value objects; sealed classes for state; Optional on return types only
- **C++** — RAII always; smart pointers only (no raw new/delete); `std::optional` over nullptr

---

## Pragmatic Rules

1. **Patterns serve the code — not the other way around.** Don't force a pattern where plain code is clearer.
2. **YAGNI is a flag, not a blocker.** If removing something breaks testability or extensibility that's clearly needed now, keep it — but note it.
3. **DRY applies to logic, not just syntax.** Two similar-looking blocks with different semantics are NOT duplication.
4. **SOLID violations are always worth fixing** — they compound into unmaintainable systems.
5. **One pattern at a time.** Don't stack 3 patterns to solve a simple problem.

---

## Quick Reference Card

| Principle | One-Line Rule | Violation Signal |
|-----------|--------------|-----------------|
| SRP | One class, one reason to change | Class does auth + logging + DB |
| OCP | Open to extend, closed to modify | Adding feature requires editing core class |
| LSP | Subtypes must honor parent contracts | Subclass throws where parent doesn't |
| ISP | Don't force unused interface methods | Interface with 10 methods, class uses 2 |
| DIP | Depend on abstractions, not concretions | `new ConcreteService()` inside business logic |
| DRY | Every piece of knowledge has one home | Copy-pasted logic across files |
| YAGNI | Don't build what isn't needed now | "We might need this later" comment |
| Factory | Centralize object creation | `new X()` scattered across codebase |
| Strategy | Encapsulate interchangeable algorithms | Long if/else on behavior type |
| Observer | Notify dependents without tight coupling | Direct method calls to 5 listeners |
