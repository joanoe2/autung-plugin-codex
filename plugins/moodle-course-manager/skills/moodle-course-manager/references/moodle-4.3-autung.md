# Moodle 4.3.2 — Autung REST Operations

Validated endpoints, payloads, and notes for Moodle 4.3.2 with the `local_autungpage` plugin.

## Base Endpoint

```
POST/GET {MOODLE_URL}/webservice/rest/server.php
```

Required query/body params on every call:
- `moodlewsrestformat=json`
- `wstoken` — read from environment or secrets; **never hardcode**.
- `wsfunction` — the Web Service function name.

## Course Duplication

**Function:** `core_course_duplicate_course`

| Param | Type | Required | Notes |
|-------|------|----------|-------|
| `courseid` | int | Yes | Source course numeric ID |
| `fullname` | string | Yes | New course full name |
| `shortname` | string | Yes | New course short name (must be unique) |
| `categoryid` | int | Yes | Destination category ID |
| `visible` | int | No | 0 = hidden, 1 = visible (default 1) |
| `options[activities]` | int | No | 1 = duplicate activities (default 1) |
| `options[blocks]` | int | No | 1 = duplicate blocks (default 1) |
| `options[filters]` | int | No | 1 = duplicate filters (default 1) |

**Example payload (POST body, urlencoded):**

```
moodlewsrestformat=json&
wstoken=${MOODLE_TOKEN}&
wsfunction=core_course_duplicate_course&
courseid=53&
fullname=Copia - Fundamentos de Programación&
shortname=fundamentos-prog-copia&
categoryid=3&
visible=1&
options[activities]=1&
options[blocks]=1&
options[filters]=1
```

**Response:** `{ "newcourseid": <int> }` on success, or `{ exception, errorcode, message }` on failure.

## Course Creation

**Function:** `core_course_create_courses`

| Param | Type | Required | Notes |
|-------|------|----------|-------|
| `courses[0][fullname]` | string | Yes | Course full name |
| `courses[0][shortname]` | string | Yes | Unique short name |
| `courses[0][categoryid]` | int | Yes | Category ID |
| `courses[0][summary]` | string | No | Course description (HTML) |
| `courses[0][summaryformat]` | int | No | 1 = HTML, 0 = MOODLE |
| `courses[0][format]` | string | No | Course format (topics, weeks, etc.) |
| `courses[0][visible]` | int | No | 0 = hidden, 1 = visible |

**Example payload:**

```
moodlewsrestformat=json&
wstoken=${MOODLE_TOKEN}&
wsfunction=core_course_create_courses&
courses[0][fullname]=Nuevo Curso de Robótica&
courses[0][shortname]=robotica-2026&
courses[0][categoryid]=3&
courses[0][summary]=<p>Curso introductorio</p>&
courses[0][summaryformat]=1&
courses[0][format]=topics&
courses[0][visible]=1
```

**Response:** `[{ "id": <int>, "shortname": "..." }]` on success.

## Read Pages from Course

**Function:** `mod_page_get_pages_by_courses`

| Param | Type | Required | Notes |
|-------|------|----------|-------|
| `courseids[0]` | int | Yes | Course numeric ID |

**Example payload:**

```
moodlewsrestformat=json&
wstoken=${MOODLE_TOKEN}&
wsfunction=mod_page_get_pages_by_courses&
courseids[0]=53
```

**Response:** `{ pages: [{ id, course, name, content, contentformat, cmid, ... }], warnings: [] }`

Each page includes:
- `id` — page instance ID
- `cmid` — course-module ID
- `name` — page title
- `content` — HTML body
- `contentformat` — format integer (1 = HTML)

## Create Page (Autung Plugin)

**Function:** `local_autungpage_create_page`

| Param | Type | Required | Notes |
|-------|------|----------|-------|
| `courseid` | int | Yes | Target course ID |
| `name` | string | Yes | Page title |
| `content` | string | No | HTML content (default empty) |
| `contentformat` | int | No | 1 = HTML (default 1) |
| `section` | int | No | Section number (default 0) |

**Example payload:**

```
moodlewsrestformat=json&
wstoken=${MOODLE_TOKEN}&
wsfunction=local_autungpage_create_page&
courseid=53&
name=Introducción a los Bucles&
content=<h2>Bucles en programación</h2><p>...</p>&
contentformat=1&
section=1
```

**Response:** `{ pageid: <int>, cmid: <int> }` on success.

## Update Page (Autung Plugin)

**Function:** `local_autungpage_update_page`

**⚠️ There is only ONE id parameter, and it is named `pageid` — there is no separate
`cmid` parameter.** Sending `cmid=...` fails with `invalid_parameter_exception` because
the field isn't declared in `execute_parameters()`. Worse, `pageid` is resolved by trying
`page.id` (the page **instance** ID, global across the whole site) FIRST, and only falls
back to treating the value as a course-module ID if no page instance has that id. Page
instance IDs and course-module IDs are independent, unrelated numeric sequences — if the
cmid you want to target happens to collide with an unrelated page's instance id anywhere
on the site, `local_autungpage_update_page` silently updates that unrelated page instead,
returning success. **Confirmed incident (2026-08-24, course 34 deploy): passing
`pageid=1410` intending cmid=1410 instead matched an unrelated page instance 1410 in
course 48 (cmid=2075), because instance ids are global.**

**Safe pattern:** always resolve the real page **instance id** first via
`mod_page_get_pages_by_courses` (course 34, or use `core_course_get_contents` and read
each page module's `instance` field), then pass that instance id as `pageid`. Only fall
back to passing the raw cmid value directly when you cannot resolve the instance id, and
in that case verify the response's echoed `cmid` field matches the cmid you intended
**before trusting `status:true`** — a successful response with the wrong `cmid` in it
means you hit the wrong page.

| Param | Type | Required | Notes |
|-------|------|----------|-------|
| `pageid` | int | Yes | Page **instance** ID preferred; raw cmid only as a fallback — see warning above |
| `name` | string | No | New title (omit to keep current) |
| `content` | string | No | New HTML content (omit to keep current) |
| `contentformat` | int | No | 1 = HTML |

**Example payload (by page instance id — preferred):**

```
moodlewsrestformat=json&
wstoken=${MOODLE_TOKEN}&
wsfunction=local_autungpage_update_page&
pageid=1667&
name=Nuevo Título&
content=<h2>Contenido actualizado</h2>&
contentformat=1
```

**Response:** `{ status: true, pageid, cmid, name, content }` on success — **always check
the returned `cmid` matches your target** — or `{ exception, errorcode, message }` on
failure.

## Validated IDs (Demo Instance)

These IDs were confirmed working on the demo Moodle instance:

| Resource | ID | Notes |
|----------|----|-------|
| Demo course | `53` | Source course for duplication and page operations |
| Page instance | `1667` | Updated successfully via `local_autungpage_update_page` |
| Course module | `2369` | CMID for page 1667; update confirmed |
| Page instance | `1666` | Updated successfully via `local_autungpage_update_page` |
| Course module | `2368` | CMID for page 1666; update confirmed |

## Important Notes

- **Do NOT use `core_page_*` functions** — they do not exist in Moodle 4.3.2. Page operations use `mod_page_*` (core) or `local_autungpage_*` (custom plugin).
- All `wstoken` values must come from environment variables, secret stores, or explicit user input. Never embed tokens in code, logs, or prompts.
- Course identifiers can be numeric `id`, `idnumber`, or `shortname`. Resolve to numeric ID before calling functions that require it.
- Page targets accept either `pageid` (instance ID) or `cmid` (course-module ID). Use `mod_page_get_pages_by_courses` to map between them.
- On any error, Moodle returns `{ exception, errorcode, message, debuginfo }`. Surface these to the user for troubleshooting.
