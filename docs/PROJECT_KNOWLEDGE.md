# Project Knowledge Base — Go Rate Limiter

> **Purpose of this document**
> This is the single source of truth for *how* and *why* this project is built the way it is.
> It is a **living document** — it is populated **incrementally as the project is built**.
> Nothing is written here in advance. An entry is added only when the corresponding folder,
> file, function, endpoint, or design decision is actually introduced into the codebase.
>
> **Audience:** future maintainers, new contributors, reviewers, and the author's future self.
>
> **Update rules:**
> - When a new **folder** is created → add an entry to [§3 Folder Application Knowledge](#3-folder-application-knowledge).
> - When a new **endpoint** is added → add an entry to [§4 Endpoints Catalogue](#4-endpoints-catalogue).
> - When a new **function / method** is written → add an entry to [§5 Function Catalogue](#5-function-catalogue).
> - When a non-trivial **choice** is made → add an entry to [§2 Design Decisions](#2-design-decisions).
> - When **config** is added or changed → update [§6 Configuration Reference](#6-configuration-reference).
> - Every change → append a line to [§8 Build Log](#8-build-log-chronological).

---

## Table of Contents

1. [Project Overview](#1-project-overview)
2. [Design Decisions](#2-design-decisions)
3. [Folder Application Knowledge](#3-folder-application-knowledge)
4. [Endpoints Catalogue](#4-endpoints-catalogue)
5. [Function Catalogue](#5-function-catalogue)
6. [Configuration Reference](#6-configuration-reference)
7. [Testing Strategy](#7-testing-strategy)
8. [Build Log (chronological)](#8-build-log-chronological)

---

## 1. Project Overview

**Name:** Go Rate Limiter
**Goal:** A production-grade Token Bucket rate limiter implemented as Gin middleware, shipped as a
full-stack demo (Go backend + HTML/JS frontend) that visually proves the impact of rate limiting
under load.

See [../README.md](../README.md) for the high-level introduction, architecture, and diagrams.
This document does **not** duplicate the README — it records the *implementation-level* truth
as the project grows.

---

## 2. Design Decisions

Format for each decision:

> **D-NNN: <short title>**
> - **Context:** What problem / situation prompted the decision.
> - **Alternatives:** What else was considered.
> - **Decision:** What was chosen.
> - **Consequences:** What this locks in, and what it makes easy / hard later.
> - **Date / commit:**

_No decisions recorded yet. The first entry will be added when the first implementation choice is made._

<!-- New decisions appended below -->

---

## 3. Folder Application Knowledge

One entry per folder that actually exists in the repository. Do not add entries for folders that
are only planned — add them the moment the folder is created.

Format:

> ### `path/to/folder/`
> - **Created:** YYYY-MM-DD
> - **Role:** one-sentence summary of what lives here.
> - **Why it exists:** why this code belongs in its own folder.
> - **Depends on:** which internal packages it imports.
> - **Depended on by:** which internal packages import it.
> - **Files:** bullet list — `filename.go` — one-line purpose.

### `docs/`
- **Created:** 2026-04-05
- **Role:** Project knowledge base and supporting documentation.
- **Why it exists:** The README targets end users of the project; this folder targets the people
  building and maintaining it.
- **Depends on:** nothing.
- **Depended on by:** nothing (documentation only).
- **Files:**
  - `PROJECT_KNOWLEDGE.md` — this living document.

<!-- New folder entries appended below as folders are created -->

---

## 4. Endpoints Catalogue

One entry per HTTP endpoint that exists in the codebase. Added the moment the route is registered.

Format:

> ### `METHOD /path`
> - **Added:** YYYY-MM-DD
> - **Purpose:** what the endpoint does for the caller.
> - **Rate-limited:** yes / no.
> - **Request:** headers / query params / body shape.
> - **Responses:** 2xx shape, relevant 4xx/5xx cases.
> - **Handler:** `package.FunctionName` in [file](relative/path).
> - **Notes:** edge cases, auth, idempotency, etc.

_No endpoints implemented yet._

<!-- New endpoint entries appended below -->

---

## 5. Function Catalogue

One entry per **exported** (public) function or method, added when it is written.
Unexported helpers are documented here only if they carry non-obvious logic.

Format:

> ### `package.FunctionName`
> - **Added:** YYYY-MM-DD
> - **File:** [relative/path](../relative/path)
> - **Signature:** full Go signature.
> - **Purpose:** one or two sentences.
> - **Inputs:** each parameter explained.
> - **Outputs:** return values explained.
> - **Errors:** what errors it can return and why.
> - **Concurrency:** safe / not safe / requires external lock.
> - **Used by:** callers inside this project.

_No functions implemented yet._

<!-- New function entries appended below -->

---

## 6. Configuration Reference

Every env var / flag the application reads. Kept in sync with `internal/config/` the moment
config keys are introduced.

| Name | Type | Default | Purpose | Added |
|---|---|---|---|---|

_No configuration keys defined yet._

<!-- New config rows appended below -->

---

## 7. Testing Strategy

Filled in as tests are written. Each entry records what layer of the test pyramid the test
belongs to and what it guarantees.

| Test file | Layer (unit / concurrency / integration / load) | What it verifies | Added |
|---|---|---|---|

_No tests written yet._

<!-- New test rows appended below -->

---

## 8. Build Log (chronological)

Append-only history of every meaningful change to the project. New rows go at the bottom.

| Date | Change | Notes |
|---|---|---|
| 2026-04-05 | `plan.txt` captured the initial concept | High-level goal: 100 req/min token bucket |
| 2026-04-05 | `README.md` authored | Introduction, real-world use cases, architecture, diagrams |
| 2026-04-05 | `docs/` folder and `docs/PROJECT_KNOWLEDGE.md` created | Empty living knowledge base, ready to be filled in as the build progresses |

<!-- New rows appended below -->
