# EduMatch REST API

API prefix: `/api/v1`. Protected routes require `Authorization: Bearer <access_token>`. JSON errors use `{"error":"..."}`. IDs are numeric. List routes cap page size at 100.

## Authentication and profile

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| POST | `/auth/register` | Public | Create a student account; accepted fields: name, email, password, university, course, skills |
| POST | `/auth/login` | Public | Login and receive access/refresh tokens |
| POST | `/auth/refresh` | Public | Rotate refresh token |
| POST | `/auth/logout` | Public | Revoke refresh token |
| GET | `/users/me` | User | Read own profile |
| PUT | `/users/me` | User | Edit profile and skill names |
| POST | `/users/me/avatar` | User | Upload JPEG/PNG/WebP avatar, maximum 5 MiB |
| PUT | `/users/me/skills` | User | Update levels: `[ {"name":"Go","level":4} ]` |
| POST | `/users/me/skills/verification` | User | Request proof review: `{ "name":"Go", "source":"github", "reference":"https://..." }` |
| GET | `/users` | User | Search students; query: `search`, `skills`, `course`, `university`, `min_rating`, `sort`, `limit`, `offset` |
| GET | `/users/:id` | User | View a public profile |
| GET | `/skills` | Public | List available skills |
| PATCH | `/admin/users/:userID/skills/:skillID/verify` | Curator/Admin | Approve a previously submitted skill proof |

Profile update accepts `name`, `bio`, `university`, `course`, `city`, `github_url`, `portfolio_url`, `certificates` (URLs), `hours_per_week`, and `skills` (skill-name array). `role`, rating, reliability, and verification state are not client-writable.

## Projects and applications

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| GET | `/projects` | User | Search/filter projects; query: `search`, `stack`, `status`, `deadline_after`, `deadline_before`, `sort`, `suitable`, `limit`, `offset` |
| POST | `/projects` | User | Create project; creator becomes project author |
| GET | `/projects/:id` | User | Project details, members and stack |
| PUT | `/projects/:id` | Owner | Edit project |
| DELETE | `/projects/:id` | Owner | Soft-delete project |
| GET | `/projects/mine` | User | Projects joined or created by current user |
| GET | `/projects/recommended` | User | Skill-based recommendations |
| POST | `/projects/:id/applications` | User | Apply with `{ "message":"..." }` |
| GET | `/applications/mine` | User | List own applications |
| GET | `/applications/incoming` | User | List applications to owned projects |
| PATCH | `/applications/:id/status` | Owner | Set `accepted` or `rejected` |

Project create/update accepts `title`, `description`, `format`, `deadline` (`YYYY-MM-DD`), `status`, `capacity`, and `stack` (skill-name array). Owner checks and state validation are performed on the backend. Project listing returns `{ "items": [...], "total": n }`.

## Smart Team Builder and invitations

`PUT /projects/:id/roles` replaces the project roles. Only the project owner may configure roles. Existing role assignments or pending invitations must be resolved before roles can be replaced.

```json
[
  {
    "name": "Backend Developer",
    "hours_per_week": 8,
    "required_skills": [
      { "name": "Go", "min_level": 3, "weight": 1.0 },
      { "name": "PostgreSQL", "min_level": 2, "weight": 0.8 }
    ]
  }
]
```

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| GET | `/projects/:id/roles` | User | Read project roles |
| PUT | `/projects/:id/roles` | Owner | Replace roles and requirements |
| POST | `/projects/:id/team-builder` | Owner | Calculate candidate scores and three team variants |
| POST | `/projects/:id/invitations` | Owner | Invite `{ "student_id": 12, "role_id": 4 }` |
| GET | `/invitations/mine` | User | List incoming invitations |
| GET | `/invitations/outgoing` | User | List invitations created by current user |
| PATCH | `/invitations/:id/respond` | Invitee/Owner | Set status `accepted`, `rejected`, or owner-only `cancelled` |

Candidate score is `0.6 × Skills + 0.2 × Time + 0.2 × Reliability`. A verified skill uses factor `1.0`, an unverified skill `0.6`; scores below 40 are ineligible. Reliability is the average of persisted peer reviews scaled to 0–100. Acceptance locks and checks invitation state, project capacity, role occupancy, and the two-active-project limit in a PostgreSQL transaction.

## Peer review

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| POST | `/projects/:id/peer-reviews` | Team member | Submit one review after project completion |

```json
{ "reviewee_id": 12, "reliability": 5, "skills": ["Go"], "comment": "Надёжный участник" }
```

Both users must be members of the completed project. Self-review and duplicate reviewer/reviewee/project combinations are rejected. Listed skills must already belong to the reviewee and are confirmed as `peer_review` within the same transaction.

## Telegram and notifications

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| POST | `/telegram/link-token` | User | Create a one-time deep link that expires in 10 minutes |
| GET | `/telegram/account` | User | Check whether Telegram is linked |
| PATCH | `/telegram/notifications` | User | Toggle `{ "enabled": true }` |
| GET | `/notifications` | User | List in-app notifications |
| PATCH | `/notifications/:id/read` | Owner | Mark one in-app notification read |
| PATCH | `/notifications/read-all` | User | Mark all in-app notifications read |
| GET | `/notifications/history` | User | Read delivery log with attempts and errors |

Telegram runs with polling in the `telegram-bot` Compose profile. `/start <token>` consumes the hashed one-use link, `/projects` lists the user's projects, `/invites` lists pending invitations, and `/on`/`/off` toggle messages. Incoming invitation notifications include Accept/Decline inline buttons; callbacks verify the linked Telegram account before updating PostgreSQL. Reminder jobs are hourly; notification dedupe keys prevent repeated deadline and invite reminders. Failed Telegram sends are retried at most three times.

## Dashboard, chat and health

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| GET | `/dashboard` | User | Dashboard data and unread counts |
| GET/POST | `/projects/:id/messages` | Project member | Read or send chat messages |
| GET | `/health` | Public | Process health endpoint |
| WebSocket | `/ws/projects/:id` | Project member | Live project chat; pass the access token in the `Sec-WebSocket-Protocol` header (browser subprotocol) |
