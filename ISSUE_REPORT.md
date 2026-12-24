# HireFlow Jobs & ATS — Round 2 Issue Report

Job board, candidate applications, recruiter pipeline stages, and resume/logo uploads.

Total challenges: **27** across **7 segregated categories** (Frontend, Backend, Database / MongoDB, Authentication, Redis, Cloudinary, Admin Panel).


## Frontend

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 01 | Missing company logo fallback | Low | View `/jobs` when `logoUrl` is missing; the card renders a broken image. |
| 02 | Remote filter still displays Onsite jobs | Low | Select `Remote` filter; client filter checks truthiness instead of `job.workMode === 'Remote'`. |
| 03 | Stale filter response replaces current job list | High | Switch rapidly from `Remote` (delayed) to `All`. When `Remote` resolves last, it overwrites `All`. |
| 04 | Temp password modal reuses previous candidate's password | Low | Reset Candidate A's password, close modal, open Candidate B's modal; stale password remains visible. |

## Backend

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 05 | Candidate can apply to a `closed` job posting | Moderate | Send `POST /api/applications` for a `closed` job; backend does not check `job.Status == "open"`. |
| 06 | ATS stage allows moving `rejected` candidate directly to `hired` | Moderate | Call `PUT /api/applications/:id/status` from `rejected` to `hired`; missing stage transition validation. |
| 07 | Invalid salary range (`minSalary > maxSalary`) returns `200` empty | Low | Query `GET /api/jobs?minSalary=200000&maxSalary=50000`; returns `200 []` instead of `400` validation error. |
| 08 | Duplicate application check is case-sensitive on email | Moderate | Apply with `User@Mail.com` then `user@mail.com`; backend treats them as distinct applicants. |

## Database / MongoDB

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 09 | Work mode filter fetches all jobs and filters in Go | Moderate | Call `GET /api/jobs?workMode=Remote`. MongoDB `Find` queries `{}` instead of filtering in BSON. |
| 10 | Archived jobs included in public job count | Low | Archive a job; `CountDocuments` omits `status: "open"`. |
| 11 | `scheduledAt` timestamp stored as string instead of `time.Time` | Moderate | Create or update an application; `scheduledAt` is stored as a string, breaking chronological sorting. |

## Authentication

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 12 | Candidate sees Recruiter `/admin` job creation controls | Moderate | Sign in as `candidate` and open `/admin`; Create Job button is clickable and fails with `403`. |
| 13 | Rejected `401` login disables Sign In button | Low | Enter a wrong password, then correct it; Sign In stays disabled until refresh. |
| 14 | Service outage (`503`) displays 'Incorrect password' | Moderate | Simulate `503` on `/api/auth/login`; UI shows credentials error instead of temporary-outage retry message. |

## Redis

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 15 | Job feed cache key omits `workMode` filter | Moderate | Fetch `Remote` then `Onsite`; `jobCacheKey` returns the same key, serving Remote jobs under Onsite. |
| 16 | App crashes when Redis is disabled (`REDIS_DISABLED=true`) | Low | Set `REDIS_DISABLED=true` and hit `GET /api/jobs`; missing `IsRedisAvailable()` guard panics. |
| 17 | Job view counter key has no TTL (`0`) and leaks memory | Low | Increment `job:views:{id}` via `Incr` without `Expire`; keys accumulate indefinitely. |
| 18 | Closing a job does not invalidate cached job feed | Moderate | Close a job in Recruiter panel; public `/jobs` still lists it as open until TTL expires. |

## Cloudinary

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 19 | Wrong multipart field name (`upload`) breaks logo uploads | Low | `uploadImage` appends `upload` while `UploadImage` expects `image`, returning `400`. |
| 20 | Slow upload times out at `3000ms` | High | Throttle network while uploading a company logo; request aborts at `3000ms`. |
| 21 | Failed logo upload wipes entered job form fields | Moderate | Trigger upload `500`; `catch` clears form inputs and aborts submission. |

## Admin Panel

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 22 | Admin job deadline edit stores strings instead of Dates | Moderate | In `admin/` Jobs, edit `endDate` via `PUT /api/jobs/:id`. Backend stores a raw string instead of `time.Time`. |
| 23 | Admin candidate search is case-sensitive and ignores Candidate ID | Low | On `admin/` Candidates page, search `cand` or `priya` in lowercase. Matching rows like `CAND001` or `Priya` vanish. |
| 24 | Candidate password reset modal reuses previous temp password | Low | Reset Candidate A's password in `admin/`, close modal, and open Reset Password for Candidate B. Candidate A's password remains shown. |
| 25 | ATS pipeline allows approving a cancelled/rejected candidate | Moderate | In `admin/` Applications, click **Approve** on a `cancelled` applicant. Both UI and `UpdateApplicationStatus` permit it. |
| 26 | Non-super-admin recruiter sees Super Admin account controls | Moderate | Log into `admin/` as a regular `admin` and open **Candidates & Admins**. **Add Admin** and **Delete** buttons stay active and fail with `403`. |
| 27 | ATS audit logs pagination repeats or drops entries | Moderate | Browse Page 1 → Page 2 in `admin/` **Audit Logs** or click **Next** past `totalPages`. `GetAuditLogs` skips `(page - 1) * (limit - 1)` and **Next** never disables. |
