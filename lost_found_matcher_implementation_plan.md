# Lost & Found Matcher — Implementation Plan

## 1. Goal

Build a small university lost-and-found application that identifies potential matches between lost-item and found-item reports.

The application must support:

1. Creating lost-item reports.
2. Creating found-item reports.
3. Viewing potential matches.
4. Showing why a match was considered relevant.
5. Keeping the matching logic explainable and deterministic.

The assessment intentionally leaves the definition of a "match" open. Make reasonable assumptions and document them rather than overbuilding the system.

## 2. Scope

### In scope

- Lost and found report creation.
- Persistent storage in PostgreSQL.
- REST API.
- Simple web UI.
- Matching lost reports against found reports.
- Weighted match scoring.
- PostgreSQL trigram text similarity.
- Match explanations/reasons.
- Basic validation and error handling.
- Seed/sample data for demonstrating the matcher.
- Docker Compose for local development.
- README with architecture, assumptions, matching approach, technical decisions, limitations, and AI usage.

### Explicitly out of scope

Do not implement unless there is substantial time remaining:

- Authentication/user accounts.
- Notifications.
- Chat between users.
- Image recognition.
- Mobile applications.
- Complex geospatial infrastructure.
- Machine-learning model training.
- Real-time matching.
- Admin dashboard.
- Claim verification/workflows.
- Production deployment infrastructure.

The priority is a small, complete, thoughtful application rather than a large feature set.

---

# 3. Suggested Technology Stack

Use the following unless there is a strong reason to change it:

- Backend: Go
- Database: PostgreSQL
- Frontend: React + TypeScript
- API: REST/JSON
- Database migrations: SQL migration files
- Local environment: Docker Compose
- Text similarity: PostgreSQL `pg_trgm`

Keep dependencies minimal.

---

# 4. High-Level Architecture

```text
                    ┌─────────────────────┐
                    │      Frontend       │
                    │                     │
                    │ Report forms        │
                    │ Reports             │
                    │ Match results       │
                    └──────────┬──────────┘
                               │ REST
                               ▼
                    ┌─────────────────────┐
                    │      Go API         │
                    │                     │
                    │ Report handlers     │
                    │ Report service      │
                    │ Matching service    │
                    └──────────┬──────────┘
                               │ SQL
                               ▼
                    ┌─────────────────────┐
                    │    PostgreSQL       │
                    │                     │
                    │ reports             │
                    │ pg_trgm             │
                    └─────────────────────┘
```

Keep the architecture simple. Do not introduce microservices.

---

# 5. Database Schema

Use one `reports` table for both lost and found reports.

```sql
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TYPE report_type AS ENUM (
    'lost',
    'found'
);

CREATE TABLE reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    type report_type NOT NULL,

    title TEXT NOT NULL,
    description TEXT,

    category TEXT NOT NULL,
    color TEXT,

    location TEXT NOT NULL,

    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    deleted_at TIMESTAMPTZ
);
```

Indexes:

```sql
CREATE INDEX idx_reports_type
    ON reports (type);

CREATE INDEX idx_reports_occurred_at
    ON reports (occurred_at);

CREATE INDEX idx_reports_category
    ON reports (category);

CREATE INDEX idx_reports_location
    ON reports (location);

CREATE INDEX idx_reports_text_trgm
    ON reports
    USING GIN (
        (title || ' ' || COALESCE(description, ''))
        gin_trgm_ops
    );
```

Do not create separate category/color/location tables for this assessment.

Do not create a persistent `matches` table initially. Matches should be calculated dynamically so that scoring rules can be changed without stale match records.

---

# 6. Report Model

A report contains:

```text
id
type             lost | found
title
description
category
color
location
occurred_at
created_at
deleted_at
```

Example lost report:

```json
{
  "type": "lost",
  "title": "Black backpack",
  "description": "Black backpack containing a laptop charger",
  "category": "backpack",
  "color": "black",
  "location": "library",
  "occurred_at": "2026-08-17T14:00:00+03:00"
}
```

Example found report:

```json
{
  "type": "found",
  "title": "Dark backpack",
  "description": "Dark-colored backpack found near the library entrance",
  "category": "backpack",
  "color": "dark",
  "location": "library",
  "occurred_at": "2026-08-17T18:00:00+03:00"
}
```

---

# 7. Matching Algorithm

The matching system should be deterministic, explainable, and based on multiple signals.

Use an initial weighted score:

| Signal | Weight |
|---|---:|
| Text similarity | 30% |
| Category | 25% |
| Location | 20% |
| Color | 15% |
| Time proximity | 10% |

Total = 100%.

The exact weights are an implementation assumption and should be documented in the README.

## 7.1 Text similarity

Use PostgreSQL `pg_trgm`.

Compare:

```sql
title || ' ' || COALESCE(description, '')
```

from the lost report against the same combined text from found reports.

Use:

```sql
similarity(...)
```

to obtain a score between 0 and 1.

Multiply by `0.30`.

---

## 7.2 Category score

Initial rule:

```text
same category    = 1.0
different        = 0.0
```

Contribution:

```text
category_score * 0.25
```

---

## 7.3 Location score

Initial rule:

```text
same location    = 1.0
different        = 0.0
```

Contribution:

```text
location_score * 0.20
```

Keep location as a controlled string for this assessment.

Do not introduce PostGIS unless there is a concrete need.

---

## 7.4 Color score

Initial rule:

```text
same color       = 1.0
different        = 0.0
missing color    = 0.0
```

The implementation may optionally recognize a small set of equivalent colors such as:

```text
dark -> black
grey -> gray
```

Only do this if it remains simple and well documented.

Contribution:

```text
color_score * 0.15
```

---

## 7.5 Time score

Calculate the absolute difference between `occurred_at` values.

Suggested scoring:

```text
<= 6 hours       = 1.0
<= 24 hours      = 0.8
<= 3 days        = 0.5
<= 7 days        = 0.2
> 7 days         = 0.0
```

Contribution:

```text
time_score * 0.10
```

This is intended to make a backpack lost Monday afternoon and found Monday evening more plausible than an otherwise similar backpack found two weeks later.

---

# 8. Match Classification

After calculating the weighted score:

```text
score >= 0.80    Strong match
score >= 0.60    Possible match
score >= 0.40    Weak match
score < 0.40     Do not show
```

Only return matches with a score of at least `0.40`.

The frontend should display both the score and classification.

Example:

```text
87% — Strong Match
```

---

# 9. Match Explanations

Do not return only a numeric score.

Each match should contain reasons explaining the score.

Example:

```json
{
  "report_id": "uuid",
  "score": 0.87,
  "confidence": "strong",
  "reasons": [
    "Same category: backpack",
    "Same location: library",
    "Similar color: black/dark",
    "Found 4 hours after the item was reported lost",
    "Description is highly similar"
  ]
}
```

The matching service should generate these reasons from the same signals used to calculate the score.

Avoid having separate logic that can contradict the score.

---

# 10. Candidate Selection

When matching a lost report:

1. Load the lost report.
2. Search only `found` reports.
3. Exclude deleted reports.
4. Use a reasonable time window, initially +/- 7 days.
5. Calculate matching signals.
6. Calculate weighted score.
7. Generate explanations.
8. Remove matches below the threshold.
9. Sort descending by score.

For a found report, perform the inverse operation against lost reports.

Conceptually:

```text
Lost report
    |
    v
Candidate found reports
    |
    +-- time window
    +-- not deleted
    |
    v
Calculate signals
    |
    v
Weighted score
    |
    v
Generate explanations
    |
    v
Filter score >= 0.40
    |
    v
Sort by score DESC
```

---

# 11. REST API

Implement only the endpoints needed by the UI.

## Create report

```http
POST /api/reports
```

Request:

```json
{
  "type": "lost",
  "title": "Black backpack",
  "description": "Black backpack containing a laptop charger",
  "category": "backpack",
  "color": "black",
  "location": "library",
  "occurred_at": "2026-08-17T14:00:00+03:00"
}
```

Support both:

```text
lost
found
```

## Get reports

```http
GET /api/reports
```

Optional:

```http
GET /api/reports?type=lost
GET /api/reports?type=found
```

## Get a single report

```http
GET /api/reports/{id}
```

## Get matches

```http
GET /api/reports/{id}/matches
```

Response:

```json
{
  "matches": [
    {
      "report_id": "uuid",
      "score": 0.87,
      "confidence": "strong",
      "reasons": [
        "Same category: backpack",
        "Same location: library",
        "Found 4 hours after the item was reported lost"
      ]
    }
  ]
}
```

Do not implement unnecessary endpoints.

---

# 12. Backend Structure

Use a clean but lightweight structure.

Suggested:

```text
backend/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── reports/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   ├── matching/
│   │   ├── service.go
│   │   ├── scoring.go
│   │   └── model.go
│   └── database/
│       └── ...
├── migrations/
│   ├── 001_create_reports.up.sql
│   └── 001_create_reports.down.sql
├── Dockerfile
└── go.mod
```

Do not over-engineer dependency injection or introduce unnecessary abstractions.

---

# 13. Frontend

Create three primary views/components.

## Report form

Fields:

- Type: Lost / Found
- Title
- Description
- Category
- Color
- Location
- Date/time

Provide basic validation.

Required:

- type
- title
- category
- location
- occurred_at

Description and color can be optional.

## Reports view

Display recent reports with:

- Item title
- Lost/found type
- Category
- Location
- Date
- Match count or link to matches

## Match view

Display:

```text
Potential Matches

87% — Strong Match
Dark backpack
Found at Library
Monday 18:00

Why this matched:
✓ Same category
✓ Same location
✓ Similar color
✓ Close in time
✓ Similar description
```

Make the score and reasons visually clear.

---

# 14. Validation

Backend validation is authoritative.

Validate:

- valid report type
- non-empty title
- non-empty category
- non-empty location
- valid timestamp
- reasonable string lengths

Suggested maximum lengths:

```text
title        200
description  2000
category     100
color        100
location     200
```

Return appropriate HTTP status codes:

```text
201 Created
200 OK
400 Bad Request
404 Not Found
500 Internal Server Error
```

Do not expose internal database errors directly to the client.

---

# 15. Error Handling

Frontend should handle:

- API unavailable
- invalid form data
- no matches
- report not found
- server errors

Empty match state:

```text
No potential matches found.

Try checking back later as new found-item reports are submitted.
```

Do not interpret "no match" as proof that the item cannot be found.

---

# 16. Testing

Prioritize tests around the matching algorithm.

At minimum, test:

### Strong match

```text
Lost:
Black backpack
Library
Monday 14:00

Found:
Dark backpack
Library
Monday 18:00

Expected:
>= 0.80
```

### Weak/non-match

```text
Lost:
Black backpack
Library
Monday

Found:
Black backpack
Football field
Two weeks later

Expected:
low score / not returned
```

### Different categories

```text
Lost:
Backpack

Found:
Wallet

Expected:
significantly lower score
```

### Text similarity

Test similar and unrelated descriptions.

### Missing optional fields

Ensure missing color/description does not crash the matcher.

### Directionality

Ensure lost reports only match found reports and vice versa.

---

# 17. Seed Data

Create realistic seed data demonstrating different outcomes.

Include:

1. Strong match.
2. Possible match.
3. Weak match that is filtered out.
4. Completely unrelated report.
5. Report with missing optional fields.

Example:

```text
Lost:
Black backpack containing laptop charger
Library
Monday 14:00

Found:
Dark backpack
Library entrance
Monday 18:00
```

This should demonstrate a strong match.

Also include the assessment's idea of an otherwise similar backpack found much later/different location to demonstrate why the matcher considers context rather than just item names.

---

# 18. Docker Compose

Provide:

```text
docker-compose.yml
```

with:

```text
postgres
backend
frontend
```

The application should be runnable with a small number of commands.

Prefer a single documented command such as:

```bash
docker compose up --build
```

if practical.

---

# 19. README

The README must explicitly document:

## Approach

Explain that the application uses structured report attributes plus PostgreSQL trigram text similarity.

## Assumptions

Document:

- what constitutes a potential match
- supported report fields
- time window
- score weights
- match thresholds
- how missing fields are handled

## Matching system

Explain each signal and its weight.

Example:

```text
Text        30%
Category    25%
Location    20%
Color       15%
Time        10%
```

## Technical decisions

Explain:

- why PostgreSQL
- why `pg_trgm`
- why deterministic weighted scoring
- why matches are calculated dynamically
- why the application is not using an external ML service

## Not implemented

Explicitly list intentionally omitted features.

## Future improvements

Mention potential production improvements such as:

- image support
- semantic embeddings
- better location modeling
- user accounts
- notifications
- claim/verification workflows
- feedback-driven ranking

## AI usage

Briefly describe what AI tools were used for and what decisions/code were reviewed or modified manually.

---

# 20. Implementation Order

Implement in this order.

### Phase 1 — Database

- [ ] Create PostgreSQL Docker setup.
- [ ] Add `pg_trgm`.
- [ ] Create `reports` table.
- [ ] Add indexes.
- [ ] Add migrations.
- [ ] Add seed data.

### Phase 2 — Backend

- [ ] Initialize Go service.
- [ ] Implement database connection.
- [ ] Implement report repository.
- [ ] Implement create report.
- [ ] Implement get reports.
- [ ] Implement get report.
- [ ] Implement matching service.
- [ ] Implement weighted scoring.
- [ ] Implement match explanations.
- [ ] Implement matches endpoint.
- [ ] Add validation.
- [ ] Add error handling.

### Phase 3 — Matching Tests

- [ ] Test strong match.
- [ ] Test possible match.
- [ ] Test weak/non-match.
- [ ] Test category differences.
- [ ] Test text similarity.
- [ ] Test time scoring.
- [ ] Test missing fields.
- [ ] Test lost/found directionality.

### Phase 4 — Frontend

- [ ] Create application shell.
- [ ] Implement report form.
- [ ] Implement reports list.
- [ ] Implement match results.
- [ ] Display match reasons.
- [ ] Add loading states.
- [ ] Add empty states.
- [ ] Add error states.
- [ ] Add basic responsive styling.

### Phase 5 — Integration

- [ ] Connect frontend to backend.
- [ ] Verify database migrations.
- [ ] Verify seed data.
- [ ] Run complete flow:
      create lost report -> find matches.
- [ ] Run complete flow:
      create found report -> find matches.

### Phase 6 — Documentation

- [ ] Write README.
- [ ] Document assumptions.
- [ ] Document scoring.
- [ ] Document technical decisions.
- [ ] Document limitations.
- [ ] Document AI usage.
- [ ] Add run instructions.
- [ ] Capture screenshots.

---

# 21. Important Engineering Constraints

The coding agent should follow these constraints:

1. Keep the application small.
2. Do not add features just because they are technically interesting.
3. Prefer simple, readable code.
4. Keep matching deterministic and explainable.
5. Do not introduce an ML/LLM dependency unless explicitly requested.
6. Keep the matching weights centralized so they can easily be changed.
7. Do not persist calculated matches initially.
8. Keep PostgreSQL responsible for text similarity and data filtering.
9. Keep business logic understandable in Go.
10. Add tests for matching behavior before polishing the UI.
11. Do not hide scoring logic behind opaque abstractions.
12. Document assumptions instead of pretending ambiguous requirements are definitive.

---

# 22. Definition of Done

The implementation is complete when:

- [ ] PostgreSQL starts successfully.
- [ ] Migrations execute successfully.
- [ ] Backend starts successfully.
- [ ] Frontend starts successfully.
- [ ] A user can submit a lost report.
- [ ] A user can submit a found report.
- [ ] Reports are persisted.
- [ ] A lost report can return matching found reports.
- [ ] A found report can return matching lost reports.
- [ ] Matches have numerical scores.
- [ ] Matches have confidence classifications.
- [ ] Matches explain why they matched.
- [ ] Low-scoring matches are filtered out.
- [ ] Matching tests pass.
- [ ] Seed data demonstrates the matcher.
- [ ] The application can be run using documented instructions.
- [ ] README explains the major decisions and limitations.

# 23. Final Priority

If time becomes limited, prioritize:

```text
1. Database
2. Report creation
3. Matching algorithm
4. Match API
5. Basic UI
6. Matching tests
7. README
8. Visual polish
```

A complete simple matcher is preferable to an incomplete application with advanced features.
