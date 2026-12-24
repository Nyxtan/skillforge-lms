# SkillForge LMS — Round 2 Issue Report

Online course catalog, enrollments, lesson progress tracking, and instructor studio.

Total challenges: **27** across **7 segregated categories** (Frontend, Backend, Database / MongoDB, Authentication, Redis, Cloudinary, Admin Panel).


## Frontend

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 01 | Missing course thumbnail fallback | Low | View `/courses` when `thumbnailUrl` is empty; broken image renders. |
| 02 | Level filter (`Beginner`) includes `Advanced` courses | Low | Select `Beginner`; filter condition uses `|| true` / loose match. |
| 03 | Stale category fetch overwrites active category | High | Switch rapidly from `Beginner` (delayed) to `Advanced`. Delayed `Beginner` response overwrites `Advanced`. |
| 04 | Back to Courses link navigates to `/` | Low | Open a course detail page directly and click **Back to Courses**; routes to `/` instead of `/courses`. |

## Backend

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 05 | Student can mark lesson complete without enrolling | High | Call `POST /api/enrollments/:courseId/complete` without an enrollment record; succeeds instead of `403`. |
| 06 | Progress percentage exceeds `100%` on repeat completion | Moderate | Complete the same lesson twice; `completedLessons` appends duplicate IDs and pushes progress >100%. |
| 07 | Instructor can delete another instructor's course | High | Send `DELETE /api/courses/:id` from a different instructor; missing owner check. |
| 08 | Quiz grading awards +1 for unanswered (`-1`) options | Moderate | Submit `-1` for unanswered questions; grading condition treats `-1 == correctOption` or awards partial credit. |

## Database / MongoDB

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 09 | Level filter scans all courses and filters in Go | Moderate | Call `GET /api/courses?level=Beginner`. MongoDB `Find` queries `{}` instead of passing `level` in BSON. |
| 10 | Draft courses leak into public catalog count | Low | Create a `draft` course; `CountDocuments` omits `status: "published"`. |
| 11 | `scheduledAt` saved as raw string instead of `time.Time` | Moderate | Create an enrollment; `scheduledAt` stores a string instead of a BSON Date. |

## Authentication

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 12 | Student sees Instructor Studio controls | Moderate | Sign in as `student` and open `/admin`; Create Course controls are visible and fail with `403`. |
| 13 | Rejected `401` login keeps Sign In disabled | Low | Fail login once, then correct password; button stays disabled. |
| 14 | Weak 4-character password accepted on signup | Low | Register with `pass`; missing password strength validation. |

## Redis

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 15 | Course cache key ignores `level` filter | Moderate | Fetch `Beginner` then `Advanced`; `courseCacheKey` omits `level`, returning Beginner courses under Advanced. |
| 16 | App panics when Redis is disabled (`REDIS_DISABLED=true`) | Low | Disable Redis and call `GET /api/courses`; missing `IsRedisAvailable()` guard panics. |
| 17 | Top-courses `ZRemRangeByRank` trims top courses instead of bottom | High | Record >100 enrollments; `ZRemRangeByRank(ctx, key, 100, -1)` evicts top courses instead of `(0, -101)`. |
| 18 | Enrollment count cache not invalidated on unenroll | Moderate | Unenroll from a course; cached enrollment count remains unchanged. |

## Cloudinary

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 19 | Wrong multipart field name (`thumbnail`) breaks uploads | Low | `uploadImage` sends `thumbnail` while `UploadImage` reads `image`, returning `400`. |
| 20 | Failed thumbnail upload wipes course creation form | Moderate | Trigger upload `500` during course creation; `catch` clears entered title/syllabus. |
| 21 | Slow Cloudinary upload times out at `3000ms` | High | Upload a poster on a throttled network; times out at `3000ms` instead of `30000ms`. |

## Admin Panel

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 22 | Admin cohort start-date edit stores strings instead of Dates | Moderate | In `admin/` Courses, update `endDate` via `PUT /api/courses/:id`. Backend persists raw strings instead of `time.Time`. |
| 23 | Admin student search is case-sensitive and ignores Student ID | Low | On `admin/` Students page, search `stu` or `neha` in lowercase. Matching rows like `STU001` or `Neha` disappear. |
| 24 | Student password reset modal reuses previous temp password | Low | Reset Student A's password in `admin/`, close modal, and open Reset Password for Student B. Student A's password remains visible. |
| 25 | Admin enrollment manager allows approving a cancelled student | Moderate | In `admin/` Enrollments, click **Approve** on a `cancelled` enrollment. Both UI and backend permit the transition. |
| 26 | Non-super-admin instructor sees Super Admin controls | Moderate | Log into `admin/` as a regular `admin` and open **Students & Admins**. **Add Admin** and **Delete** buttons render and fail with `403`. |
| 27 | LMS audit logs pagination repeats or drops entries | Moderate | Navigate Page 1 → Page 2 in `admin/` **Audit Logs** or click **Next** past `totalPages`. `GetAuditLogs` skips `(page - 1) * (limit - 1)` and **Next** stays enabled. |
