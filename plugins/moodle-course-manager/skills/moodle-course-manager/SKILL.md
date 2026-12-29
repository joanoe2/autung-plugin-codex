---
name: moodle-course-manager
description: "Trigger: Moodle course, duplicate course, create course, Moodle page, update page, Moodle REST. Manage Moodle courses and pages via validated REST API calls."
license: Apache-2.0
metadata:
  author: autung
  version: "1.0"
---

## Activation Contract

Load this skill when the user asks to:
- Duplicate, create, or modify Moodle courses.
- Create or update Moodle page resources (HTML content, titles).
- Update a course page directly using its Moodle course-module ID (`cmid`) from WebView.
- Read page content from existing Moodle courses.
- Perform any Moodle LMS operation via the REST webservice.

Do not load for generic web scraping, LMS-agnostic tasks, or plugin development.

## Hard Rules

- Use Moodle REST only: `POST/GET /webservice/rest/server.php` with `moodlewsrestformat=json`.
- Never hardcode tokens. Read `wstoken` from environment, secrets, or user input.
- Confirm with the user before any destructive or write operation (create, update, delete, duplicate).
- Accept course identifiers as numeric `id`, `idnumber`, or `shortname`. Resolve before calling.
- Accept page targets as page `id` or course-module `cmid`. `local_autungpage_update_page` has only ONE id parameter, named `pageid` — there is no `cmid` parameter; sending `cmid=` fails with `invalid_parameter_exception`. Worse, `pageid` resolves against `page.id` (a site-wide page-instance id) FIRST, only falling back to cmid if no instance matches — so a raw cmid value can silently hit an unrelated page elsewhere on the site. Before updating by `cmid`, resolve its owning course via `core_course_get_course_module` (confirm with the user), then resolve the REAL page instance id via `mod_page_get_pages_by_courses` or `core_course_get_contents` and send that instance id as `pageid`. Always check the response's echoed `cmid` matches the intended target before trusting `status:true`.
- Use `core_course_duplicate_course` for full course duplication (activities + blocks + filters).
- Use `core_course_create_courses` for creating new courses from scratch.
- Use `mod_page_get_pages_by_courses` to read page content from courses.
- Use `local_autungpage_create_page` and `local_autungpage_update_page` (custom plugin) to create/edit page HTML and titles.
- **Do NOT use `core_page_*` functions** — they do not exist in Moodle 4.3.2.
- Validate all responses; surface `exception` and `errorcode` fields to the user on failure.

## Decision Gates

| Operation | WS Function | Key Params |
|-----------|------------|------------|
| Duplicate course | `core_course_duplicate_course` | `courseid`, `fullname`, `shortname`, `categoryid`, `visible`, `options` |
| Create course | `core_course_create_courses` | `courses[0][fullname]`, `shortname`, `categoryid`, etc. |
| Read pages | `mod_page_get_pages_by_courses` | `courseids[0]` |
| Create page | `local_autungpage_create_page` | `courseid`, `name`, `content`, `format` |
| Update page by page instance ID | `local_autungpage_update_page` | `pageid`, `name`, `content`, `format` |
| Resolve course for a CMID | `core_course_get_course_module` | `cmid` |
| Resolve instance ID for a CMID | `mod_page_get_pages_by_courses` or `core_course_get_contents` | `courseids[0]` / `courseid` |
| Update page by CMID | `local_autungpage_update_page` | `pageid` = resolved instance id, `name`, `content`, `format` |

## Execution Steps

1. Identify the operation type from the user request.
2. Resolve course identifiers (numeric `id`, `idnumber`, or `shortname`) before building a course-scoped payload.
3. For page updates, use `pageid` (page instance ID) exactly as provided when the user already gave an instance id. If the user provides a `cmid`, call `core_course_get_course_module` first to resolve and confirm the owning course, then resolve the real page instance id via `mod_page_get_pages_by_courses`/`core_course_get_contents` for that course, and send that instance id as `pageid` to `local_autungpage_update_page` — never send the raw cmid value as `pageid`, and never send `courseid` in that call. Verify the response's echoed `cmid` matches the intended target.
4. Build the REST payload per `references/moodle-4.3-autung.md`.
5. Confirm the action with the user if it writes or modifies data.
6. Execute the REST call and parse the JSON response.
7. Return the result: success IDs on OK, or `exception`/`errorcode` on failure.

## Output Contract

Return a structured summary:
- Operation performed (function name).
- Input identifiers resolved.
- Response summary (created IDs, updated IDs, or error details).
- Any warnings (e.g., missing optional fields, fallback resolutions).

## References

- `references/moodle-4.3-autung.md` — REST endpoints, payloads, and validated examples for Moodle 4.3.2 with Autung plugin.

## Assets

- `assets/local_autungpage/` — source code for the custom Moodle plugin that provides page creation and update web services.
- `assets/local_autungpage.zip` — installable ZIP package of the `local_autungpage` plugin.
- `assets/moodle-manager/` — Go CLI source, tests, installation script, and compiled binary.

## CMID Update Example

When Moodle WebView provides `cmid=2369`, first resolve and confirm its owning course:

```text
wsfunction=core_course_get_course_module
cmid=2369
```

This returns `cm.course` (and `cm.instance`) — show the course to the user as confirmation of which course is about to be modified. `cm.instance` from this same response is already the real page instance id you need; alternatively resolve it via `mod_page_get_pages_by_courses` for that course. Then update the page through the custom plugin using that **instance id** as `pageid` — never the raw cmid value:

```text
wsfunction=local_autungpage_update_page
pageid=<cm.instance from the resolve step, NOT 2369>
name=Updated page title
content=<p>Updated content</p>
```

**Verify before trusting success**: the response echoes `{ status, pageid, cmid, name, content }`. Confirm the returned `cmid` equals `2369` (the target you started from). If it doesn't match, `pageid` collided with an unrelated page-instance id elsewhere on the site and you just edited the wrong page — this has happened in production (Moodle courses 45/51 and again 47/48).

Do not send `courseid` to `local_autungpage_update_page`, and do not send `pageid` as a raw cmid value — always resolve it to the real page instance id first.
