# HireFlow Jobs & ATS — Round 2 Issue Report

Job board, candidate applications, recruiter pipeline stages, and resume/logo uploads.

Total challenges: **21** across **6 segregated categories** (Frontend, Backend, Database / MongoDB, Authentication, Redis, Cloudinary).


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
| 06 | ATS stage allows moving `rejected` candidate directly to `hired` | Moderate | Call `PUT /api/applications/:id/stage` from `rejected` to `hired`; missing stage transition validation. |
| 07 | Invalid salary range (`minSalary > maxSalary`) returns `200` empty | Low | Query `GET /api/jobs?minSalary=200000&maxSalary=50000`; returns `200 []` instead of `400` validation error. |
| 08 | Duplicate application check is case-sensitive on email | Moderate | Apply with `User@Mail.com` then `user@mail.com`; backend treats them as distinct applicants. |

## Database / MongoDB

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 09 | Work mode filter fetches all jobs and filters in Go | Moderate | Call `GET /api/jobs?workMode=Remote`. MongoDB `Find` queries `{}` instead of filtering in BSON. |
| 10 | Archived jobs included in public job count | Low | Archive a job; `CountDocuments` omits `status: "open"`. |
| 11 | `appliedAt` timestamp stored as string instead of `time.Time` | Moderate | Create or update an application; `appliedAt` is stored as a string, breaking chronological sorting. |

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
