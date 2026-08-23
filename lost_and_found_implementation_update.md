# Lost & Found Matcher — Updated Implementation Plan and Suggestions

This document contains suggested updates to the original implementation plan.

The original plan is already strong. The changes below focus on making the matcher more realistic, easier to demonstrate, safer for a 3-hour timebox, and more aligned with the examples in the assessment.

---

## 1. Review Summary

### What is already good

The current plan already does many things well:

- It keeps the application small and focused.
- It uses a single `reports` table for lost and found items.
- It avoids persisting matches, which keeps scoring flexible.
- It uses deterministic weighted scoring.
- It explains match results.
- It uses PostgreSQL `pg_trgm` for text similarity.
- It includes a REST API, React frontend, seed data, Docker Compose, README, and tests.
- It explicitly avoids overbuilding.

### Main risks in the original plan

The original plan has a few areas that should be updated:

1. **Exact string matching is too brittle.**
   - Example: `library` vs `library entrance`.
   - Example: `black` vs `dark`.

2. **Time matching should consider direction.**
   - A found item should usually be found after the item was lost.
   - Absolute time difference alone can make impossible timelines score too highly.

3. **The match API should return enough report data for the UI.**
   - Returning only `report_id` forces the frontend to make extra requests.

4. **The plan needs explicit time-cut decisions.**
   - The assessment is around 3 hours.
   - Some features should be marked as optional.

5. **Docker should support a simple demo flow.**
   - Ideally, `docker compose up --build` should apply migrations and seed demo data.

6. **Testing should focus on matching logic.**
   - Database integration tests can become time-consuming.
   - Pure Go unit tests around scoring are more valuable for this assessment.

---

## 2. Key Suggested Changes

| Area | Original Plan | Suggested Update | Reason |
|---|---|---|---|
| Category matching | Exact match only | Normalize strings; use controlled UI values | Reduces accidental mismatches |
| Location matching | Exact match only | Exact match + partial/contains match | Handles `library` vs `library entrance` |
| Color matching | Exact match only | Add small synonym groups | Handles `black` vs `dark` |
| Time matching | Absolute difference | Direction-aware scoring | Found items should usually be found after being lost |
| Candidate window | +/- 7 days | Direction-aware 7-day window | Prevents implausible candidates |
| Matches API | Returns `report_id` only | Return matched report summary | UI can render matches without extra requests |
| Reports list | Match count or link | Use `View matches` link/button | Match counts are unnecessary and can be expensive |
| Migrations | SQL files | Backend applies migrations on startup | Makes demo easier |
| Seed data | Manual | Optional automatic seed on startup | Makes `docker compose up --build` smoother |
| Testing | General matching tests | Add tests for partial location, color synonyms, directionality, missing fields | Covers updated matching rules |
| Scope | Comprehensive | Add explicit cut list | Protects the 3-hour timebox |

---

# Updated Implementation Plan

---

## 3. Goal

Build a small university lost-and-found application that helps identify potential matches between lost-item and found-item reports.

The application must support:

- Creating lost-item reports.
- Creating found-item reports.
- Viewing potential matches.
- Showing why a match was considered relevant.
- Keeping the matching logic explainable and deterministic.

The assessment intentionally leaves the definition of a match open. The application should make reasonable assumptions and document them clearly.

---

## 4. Definition of a Potential Match

A potential match is:

- a report of the opposite type,
- not deleted,
- within a reasonable time window,
- with a weighted similarity score of at least `0.40`.

Lost reports match found reports.

Found reports match lost reports.

Matches are not persistent. They are calculated dynamically so scoring rules can change without stale data.

---

## 5. Scope

### In scope

- Lost and found report creation.
- Persistent storage in PostgreSQL.
- REST API.
- Simple web UI.
- Dynamic matching.
- Weighted match scoring.
- PostgreSQL trigram text similarity.
- Match explanations.
- Basic validation and error handling.
- Seed/sample data.
- Docker Compose local environment.
- README with architecture, assumptions, matching logic, limitations, and AI usage.

### Explicitly out of scope

Do not implement unless there is substantial time remaining:

- Authentication/user accounts.
- Notifications.
- Chat.
- Image upload/recognition.
- Mobile apps.
- Advanced geospatial features.
- Machine-learning models.
- Real-time matching.
- Admin dashboard.
- Claim/verification workflows.
- Production deployment infrastructure.

---

## 6. Recommended Technology Stack

Use:

- Backend: Go
- Database: PostgreSQL
- Frontend: React + TypeScript
- API: REST/JSON
- Database migrations: SQL files
- Local environment: Docker Compose
- Text similarity: PostgreSQL `pg_trgm`

Suggested Go dependencies:

- `github.com/jackc/pgx/v5`
- Go standard library `net/http`

Avoid heavy frameworks unless necessary.

---

## 7. High-Level Architecture

```text
        ┌─────────────────────┐
        │      Frontend       │
        │                     │
        │ Report form         │
        │ Reports list        │
        │ Match results       │
        └──────────┬──────────┘
                   │ REST
                   ▼
        ┌─────────────────────┐
        │       Go API        │
        │                     │
        │ Report handlers     │
        │ Report service      │
        │ Matching service    │
        └──────────┬──────────┘
                   │ SQL
                   ▼
        ┌─────────────────────┐
        │     PostgreSQL      │
        │                     │
        │ reports             │
        │ pg_trgm             │
        └─────────────────────┘
```

Keep the architecture simple. Do not introduce microservices.

---

## 8. Updated Database Schema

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

### Indexes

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
        lower(title || ' ' || COALESCE(description, ''))
        gin_trgm_ops
    );
```

### Notes

- Use `TIMESTAMPTZ` for all time fields.
- Keep `deleted_at` even if delete is not exposed through the API.
- Do not create separate category, color, or location tables.
- Do not create a persistent `matches` table.

---

## 9. Report Model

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
  "location": "library entrance",
  "occurred_at": "2026-08-17T18:00:00+03:00"
}
```

---

## 10. Input Normalization

Normalize simple string fields before storing and comparing them.

For `category`, `color`, and `location`:

- trim whitespace
- convert to lowercase
- collapse multiple spaces into one space

Example:

```text
"  Library   Entrance " -> "library entrance"
```

For `title` and `description`:

- trim outer whitespace
- store as provided otherwise
- use lowercase during text similarity comparison

This improves matching without introducing complex NLP.

---

## 11. Matching Algorithm

The matching system must be:

- deterministic
- explainable
- simple
- based on multiple signals

Use weighted scoring.

| Signal | Weight |
|---|---:|
| Text similarity | 30% |
| Category | 25% |
| Location | 20% |
| Color | 15% |
| Time proximity | 10% |

Total = 100%.

These weights are documented assumptions.

---

## 12. Text Similarity

Use PostgreSQL `pg_trgm`.

Compare:

```sql
title || ' ' || COALESCE(description, '')
```

from the lost report against the same combined text from found reports.

Use lowercase for comparison:

```sql
lower(title || ' ' || COALESCE(description, ''))
```

### Suggested improvement

Use the greater of:

1. title-to-title similarity
2. combined title/description similarity

This prevents a short or different description from drowning out a very similar title.

Conceptually:

```text
text_score = max(
    similarity(lower(candidate.title), lower(source.title)),
    similarity(
        lower(candidate.title || ' ' || COALESCE(candidate.description, '')),
        lower(source.title || ' ' || COALESCE(source.description, ''))
    )
)
```

Contribution:

```text
text_score * 0.30
```

### Explanation thresholds

Use thresholds only for explanations, not for changing the score.

Examples:

```text
text_score >= 0.60 -> "Title/description text is highly similar"
text_score >= 0.30 -> "Title/description text is somewhat similar"
text_score >  0.10 -> "Some text overlap exists"
```

---

## 13. Category Score

Normalize category strings.

Initial rule:

```text
same category = 1.0
different     = 0.0
```

Contribution:

```text
category_score * 0.25
```

### Suggested assumption

Use a small controlled set of categories in the UI to reduce variation.

Examples:

```text
backpack
bag
electronics
keys
wallet
cards
clothing
books
stationery
jewelry
other
```

If category is `other`, treat category score as `0.0` because it is not a useful matching signal.

This avoids weak items matching simply because both are labeled `other`.

---

## 14. Location Score

Exact location matching is too brittle.

Example:

```text
library
library entrance
near the library
```

These should be related.

### Updated rule

Normalize location strings.

```text
exact match                     = 1.0
one location contains the other = 0.8
otherwise                       = 0.0
```

Only apply contains-matching when the shorter string has at least 3 meaningful characters.

Examples:

```text
library          vs library entrance   -> 0.8
library entrance vs library            -> 0.8
library          vs library            -> 1.0
library          vs football field     -> 0.0
```

Contribution:

```text
location_score * 0.20
```

### Explanation examples

```text
Same location: library
Location overlaps: library / library entrance
```

Do not introduce PostGIS.

---

## 15. Color Score

Normalize color strings.

Missing color:

```text
missing color = 0.0
```

Same color:

```text
same color = 1.0
```

Different color:

```text
different color = 0.0
```

### Suggested simple synonym groups

Keep this small and documented.

Examples:

```text
black: black, dark
gray: gray, grey
blue: blue, navy
```

Therefore:

```text
black vs dark -> 1.0
grey vs gray  -> 1.0
blue vs navy  -> 1.0
black vs blue -> 0.0
```

Contribution:

```text
color_score * 0.15
```

If color is missing, do not crash. Just contribute zero.

---

## 16. Time Score

The original absolute time difference is okay, but direction-aware scoring is better.

For matching, reason in terms of:

```text
found time relative to lost time
```

For a lost report matching a found report:

```text
delta = found_at - lost_at
```

For a found report matching a lost report:

```text
delta = found_at - lost_at
```

### Suggested scoring

If the found report occurs after the lost report:

```text
<= 6 hours       = 1.0
<= 24 hours      = 0.8
<= 3 days        = 0.5
<= 7 days        = 0.2
> 7 days         = 0.0
```

If the found report occurs before the lost report:

```text
within 6 hours before    = 0.5
within 24 hours before   = 0.2
more than 24 hours before = 0.0
```

This allows small user mistakes, timezone confusion, or approximate times, while still favoring logical ordering.

Contribution:

```text
time_score * 0.10
```

### Explanation examples

```text
Found 4 hours after the item was reported lost
Found 2 days after the item was reported lost
Found 3 hours before the lost report time, score reduced due to time direction
```

---

## 17. Candidate Time Window

When matching a lost report:

```text
candidate found reports:
    occurred_at >= lost_at - 24 hours
    occurred_at <= lost_at + 7 days
```

When matching a found report:

```text
candidate lost reports:
    occurred_at >= found_at - 7 days
    occurred_at <= found_at + 24 hours
```

This supports direction-aware time scoring.

Also:

- exclude deleted reports
- only search opposite report type
- calculate signals
- calculate weighted score
- filter out scores below `0.40`
- sort by score descending

---

## 18. Match Classification

After calculating weighted score:

```text
score >= 0.80    Strong match
score >= 0.60    Possible match
score >= 0.40    Weak match
score <  0.40    Do not show
```

Return only matches with score >= `0.40`.

The frontend should show both percentage and classification.

Example:

```text
87% — Strong Match
```

---

## 19. Match Explanations

Each match must include reasons.

Reasons must be generated from the same signal scores used to calculate the final score.

Do not create separate logic that can contradict the score.

Example:

```json
{
  "score": 0.87,
  "confidence": "strong",
  "reasons": [
    "Same category: backpack",
    "Location overlaps: library / library entrance",
    "Similar color: black / dark",
    "Found 4 hours after the item was reported lost",
    "Title/description text is somewhat similar"
  ],
  "report": {
    "id": "uuid",
    "type": "found",
    "title": "Dark backpack",
    "category": "backpack",
    "color": "dark",
    "location": "library entrance",
    "occurred_at": "2026-08-17T18:00:00+03:00"
  }
}
```

---

## 20. Updated REST API

Implement only endpoints needed by the UI.

### Create report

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

Response:

```http
201 Created
```

```json
{
  "id": "uuid",
  "type": "lost",
  "title": "Black backpack",
  "description": "Black backpack containing a laptop charger",
  "category": "backpack",
  "color": "black",
  "location": "library",
  "occurred_at": "2026-08-17T14:00:00+03:00",
  "created_at": "2026-08-22T10:00:00+00:00"
}
```

---

### Get reports

```http
GET /api/reports
```

Optional:

```http
GET /api/reports?type=lost
GET /api/reports?type=found
```

Response:

```json
{
  "reports": [
    {
      "id": "uuid",
      "type": "lost",
      "title": "Black backpack",
      "category": "backpack",
      "color": "black",
      "location": "library",
      "occurred_at": "2026-08-17T14:00:00+03:00",
      "created_at": "2026-08-22T10:00:00+00:00"
    }
  ]
}
```

Do not calculate match counts for every report in the list initially.

Instead, the UI can show a `View matches` action.

---

### Get one report

```http
GET /api/reports/{id}
```

Responses:

```text
200 OK
400 Bad Request
404 Not Found
```

Use `400` for malformed UUIDs and `404` for valid UUIDs that do not exist.

---

### Get matches

```http
GET /api/reports/{id}/matches
```

Response:

```json
{
  "matches": [
    {
      "score": 0.87,
      "confidence": "strong",
      "reasons": [
        "Same category: backpack",
        "Location overlaps: library / library entrance",
        "Similar color: black / dark",
        "Found 4 hours after the item was reported lost",
        "Title/description text is somewhat similar"
      ],
      "report": {
        "id": "uuid",
        "type": "found",
        "title": "Dark backpack",
        "category": "backpack",
        "color": "dark",
        "location": "library entrance",
        "occurred_at": "2026-08-17T18:00:00+03:00"
      }
    }
  ]
}
```

---

### Health endpoint

Optional but useful:

```http
GET /healthz
```

Response:

```json
{
  "status": "ok"
}
```

---

## 21. Error Format

Use a consistent JSON error format.

Example:

```json
{
  "error": {
    "message": "validation failed",
    "details": {
      "title": "title is required"
    }
  }
}
```

Do not expose internal database errors directly to clients.

---

## 22. Validation

Backend validation is authoritative.

Validate:

- `type` must be `lost` or `found`
- `title` is required
- `category` is required
- `location` is required
- `occurred_at` is required and must be a valid timestamp
- `description` and `color` are optional

Suggested max lengths:

```text
title        200
description  2000
category     100
color        100
location     200
```

Additional validation:

- trim strings
- collapse whitespace for category/color/location
- reject empty strings after trimming
- reject timestamps that cannot be parsed
- optionally reject timestamps too far in the future

Suggested HTTP codes:

```text
201 Created
200 OK
400 Bad Request
404 Not Found
500 Internal Server Error
```

---

## 23. Backend Structure

Keep it lightweight.

Suggested structure:

```text
backend/
 ├── cmd/
 │   └── server/
 │       └── main.go
 ├── internal/
 │   ├── api/
 │   │   ├── router.go
 │   │   └── middleware.go
 │   ├── database/
 │   │   ├── db.go
 │   │   └── migrations.go
 │   ├── reports/
 │   │   ├── handler.go
 │   │   ├── service.go
 │   │   ├── repository.go
 │   │   └── model.go
 │   └── matching/
 │       ├── service.go
 │       ├── scoring.go
 │       ├── reasons.go
 │       └── model.go
 ├── migrations/
 │   ├── 001_create_reports.up.sql
 │   └── 001_create_reports.down.sql
 ├── seed/
 │   └── seed.go
 ├── Dockerfile
 └── go.mod
```

Do not over-engineer dependency injection.

---

## 24. Matching Implementation Details

Centralize weights in one place.

Example:

```go
const (
    WeightText     = 0.30
    WeightCategory = 0.25
    WeightLocation = 0.20
    WeightColor    = 0.15
    WeightTime     = 0.10

    MinMatchScore     = 0.40
    WeakThreshold     = 0.40
    PossibleThreshold = 0.60
    StrongThreshold   = 0.80
)
```

Suggested confidence function:

```go
func classify(score float64) string {
    switch {
    case score >= StrongThreshold:
        return "strong"
    case score >= PossibleThreshold:
        return "possible"
    default:
        return "weak"
    }
}
```

Candidate repository query should return the candidate report and text similarity values.

Conceptually:

```sql
SELECT
    r.*,
    similarity(lower(r.title), lower($2)) AS title_similarity,
    similarity(
        lower(r.title || ' ' || COALESCE(r.description, '')),
        lower($3)
    ) AS text_similarity
FROM reports r
WHERE r.type = $1
  AND r.deleted_at IS NULL
  AND r.occurred_at BETWEEN $4 AND $5;
```

Then calculate the final score in Go.

This keeps business logic readable in Go while PostgreSQL handles text similarity and filtering.

---

## 25. Frontend

Use React + TypeScript.

Prefer a simple single-page app. Routing is optional.

A simple approach:

```text
App
 ├── ReportForm
 ├── ReportsList
 └── MatchPanel
```

When a user clicks `View matches`, show the match panel.

---

### Report form

Fields:

- Type: Lost / Found
- Title
- Description
- Category
- Color
- Location
- Date/time

Required:

- type
- title
- category
- location
- occurred_at

Optional:

- description
- color

Use dropdowns or datalists for category and location where possible.

Suggested categories:

```text
backpack
bag
electronics
keys
wallet
cards
clothing
books
stationery
jewelry
other
```

Suggested locations:

```text
library
cafeteria
coffee shop
lecture hall
gym
football field
dorms
bus stop
admin building
other
```

Color can be optional free text or dropdown:

```text
black
dark
gray
grey
white
brown
red
blue
green
yellow
purple
pink
multi
unknown
```

---

### Reports view

Display:

- title
- lost/found badge
- category
- location
- occurred_at
- `View matches` button

Do not initially show match counts.

---

### Match view

Display:

- score as percentage
- confidence label
- matched report title
- matched report type
- matched report location
- matched report time
- reasons

Example UI text:

```text
Potential Matches

87% — Strong Match
Dark backpack
Found at library entrance
Monday 18:00

Why this matched:
✓ Same category: backpack
✓ Location overlaps: library / library entrance
✓ Similar color: black / dark
✓ Found 4 hours after the item was reported lost
✓ Title/description text is somewhat similar
```

---

### Empty match state

```text
No potential matches found.

Try checking back later as new reports are submitted.
```

Do not imply that the item cannot be found.

---

### Error states

Handle:

- API unavailable
- invalid form data
- report not found
- server error
- no matches

Keep styling simple.

---

## 26. Testing

Prioritize tests around matching behavior.

Use table-driven Go tests.

### Minimum tests

#### Strong match

Input:

```text
Lost:
  title: Black backpack
  description: Black backpack containing a laptop charger
  category: backpack
  color: black
  location: library
  occurred_at: Monday 14:00

Found:
  title: Dark backpack
  description: Dark backpack found near library entrance
  category: backpack
  color: dark
  location: library entrance
  occurred_at: Monday 18:00
```

Expected:

```text
score >= 0.80
confidence = strong
```

---

#### Weak or non-match

Input:

```text
Lost:
  Black backpack
  library
  Monday

Found:
  Black backpack
  football field
  two weeks later
```

Expected:

```text
score below threshold or not returned
```

---

#### Different categories

Input:

```text
Lost:
  category: backpack

Found:
  category: wallet
```

Expected:

```text
significantly lower score
```

---

#### Partial location match

Input:

```text
location: library
location: library entrance
```

Expected:

```text
location_score > 0
```

---

#### Color synonym

Input:

```text
color: black
color: dark
```

Expected:

```text
color_score = 1.0
```

---

#### Missing optional fields

Ensure missing color or description does not crash.

Expected:

```text
matcher still returns a result or no result cleanly
```

---

#### Directionality

Ensure:

- lost reports only match found reports
- found reports only match lost reports

Also test:

```text
found significantly before lost -> low or zero time score
```

---

#### Threshold filtering

Ensure:

```text
score < 0.40 is not returned
```

---

### Optional integration tests

If time permits:

- test PostgreSQL `pg_trgm` similarity
- test candidate query
- test migration execution

Do not let this consume the whole assessment.

---

## 27. Seed Data

Seed data should demonstrate different outcomes.

Include:

1. Strong match.
2. Possible match.
3. Weak match that is filtered out.
4. Completely unrelated report.
5. Report with missing optional fields.

Use relative timestamps so the demo remains useful.

Example:

```sql
INSERT INTO reports (
    type,
    title,
    description,
    category,
    color,
    location,
    occurred_at
)
VALUES
(
    'lost',
    'Black backpack',
    'Black backpack containing a laptop charger',
    'backpack',
    'black',
    'library',
    now() - interval '3 days 6 hours'
),
(
    'found',
    'Dark backpack',
    'Dark backpack found near the library entrance, may contain laptop charger',
    'backpack',
    'dark',
    'library entrance',
    now() - interval '3 days 2 hours'
),
(
    'lost',
    'Blue water bottle',
    'Blue metal water bottle with stickers',
    'bottle',
    'blue',
    'gym',
    now() - interval '2 days 5 hours'
),
(
    'found',
    'Water bottle',
    'Found blue bottle near gym entrance',
    'bottle',
    'blue',
    'gym',
    now() - interval '2 days 1 hour'
),
(
    'lost',
    'Student ID card',
    NULL,
    'cards',
    NULL,
    'cafeteria',
    now() - interval '1 day 4 hours'
),
(
    'found',
    'Black umbrella',
    'Black umbrella left in lecture hall',
    'other',
    'black',
    'lecture hall',
    now() - interval '1 day 2 hours'
);
```

This gives:

- backpack strong match
- bottle possible/strong match
- card with missing optional fields
- unrelated umbrella report

---

## 28. Docker Compose

Provide:

```text
docker-compose.yml
backend/Dockerfile
frontend/Dockerfile
```

Example:

```yaml
services:
  postgres:
    image: postgres:16
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: lostfound
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 3s
      timeout: 3s
      retries: 10

  backend:
    build: ./backend
    environment:
      DATABASE_URL: postgres://postgres:postgres@postgres:5432/lostfound?sslmode=disable
      PORT: 8080
      SEED_ON_START: "true"
    ports:
      - "8080:8080"
    depends_on:
      postgres:
        condition: service_healthy

  frontend:
    build: ./frontend
    ports:
      - "5173:80"
    depends_on:
      - backend

volumes:
  postgres_data:
```

The exact frontend Docker setup can be either:

1. Vite dev server, simpler during development.
2. Nginx serving built static assets, better for a stable demo.

For final submission, Nginx is recommended.

Example Nginx proxy:

```nginx
server {
    listen 80;

    location /api/ {
        proxy_pass http://backend:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location / {
        root /usr/share/nginx/html;
        index index.html;
        try_files $uri $uri/ /index.html;
    }
}
```

---

## 29. Migrations and Seeding

For a smooth demo, the backend should:

1. connect to PostgreSQL
2. apply migrations on startup
3. seed data if the reports table is empty and `SEED_ON_START=true`

This allows:

```bash
docker compose up --build
```

to produce a working demo.

If automatic seeding feels too complex, provide:

```bash
docker compose exec backend /app/seed
```

or a documented `make seed` command.

---

## 30. README Requirements

The README should explicitly include:

### Approach

Explain:

- structured report attributes
- PostgreSQL trigram text similarity
- deterministic weighted scoring
- dynamic match calculation

---

### Assumptions

Document:

- what constitutes a potential match
- supported report fields
- time window
- direction-aware time scoring
- score weights
- match thresholds
- missing field handling
- location partial matching
- color synonym groups
- no authentication
- no persistent matches

---

### Matching system

Explain each signal and weight:

```text
Text        30%
Category    25%
Location    20%
Color       15%
Time        10%
```

Also explain:

```text
Strong    >= 0.80
Possible  >= 0.60
Weak      >= 0.40
Hidden    <  0.40
```

---

### Technical decisions

Explain:

- why PostgreSQL
- why `pg_trgm`
- why deterministic scoring
- why matches are calculated dynamically
- why no external ML service
- why no persistent matches table
- why one reports table is used

---

### Not implemented

Explicitly list:

- authentication
- notifications
- chat
- image upload
- claim workflow
- admin dashboard
- real-time matching
- production deployment
- mobile apps

---

### Future improvements

Mention:

- image support
- semantic embeddings
- better location modeling
- user accounts
- notifications
- claim/verification workflow
- feedback-driven ranking
- saved matches
- search and pagination

---

### AI usage

Briefly describe:

- what AI tools were used for
- what was generated
- what was manually reviewed or modified
- what decisions were made by you

Example:

```text
I used AI to help scaffold the Docker setup and review the matching algorithm.
I manually chose the scoring weights and modified the time-scoring logic because
a found item should usually appear after the lost time.
```

---

## 31. Suggested Implementation Order

This is a safer order for a timeboxed assessment.

### Phase 1 — Project skeleton and database

- Create repository structure.
- Create Docker Compose.
- Start PostgreSQL.
- Add migration files.
- Add `pg_trgm`.
- Create `reports` table.
- Add indexes.
- Verify database starts.

---

### Phase 2 — Backend report CRUD

- Initialize Go service.
- Add database connection.
- Apply migrations on startup.
- Implement report model.
- Implement repository.
- Implement create report.
- Implement list reports.
- Implement get report.
- Add validation.
- Add error handling.

---

### Phase 3 — Matching algorithm

- Centralize weights.
- Implement normalization.
- Implement text score.
- Implement category score.
- Implement location score.
- Implement color score.
- Implement time score.
- Implement weighted total.
- Implement confidence classification.
- Implement reason generation.
- Implement matches endpoint.

---

### Phase 4 — Matching tests

Test:

- strong match
- possible match
- weak/non-match
- category mismatch
- text similarity
- time scoring
- missing fields
- lost/found directionality
- threshold filtering

---

### Phase 5 — Frontend

- Create app shell.
- Implement report form.
- Implement reports list.
- Implement match results.
- Display match reasons.
- Add loading states.
- Add empty states.
- Add error states.
- Basic styling.

---

### Phase 6 — Seed data and integration

- Add seed data.
- Seed on startup or through documented command.
- Test full flow:
  - create lost report
  - view matches
  - create found report
  - view matches
- Verify Docker Compose works from clean state.

---

### Phase 7 — Documentation and screenshots

- Write README.
- Document assumptions.
- Document matching logic.
- Document limitations.
- Document AI usage.
- Capture screenshots:
  - report form
  - reports list
  - match results with reasons

---

## 32. Time-Cut Plan

If time becomes limited, reduce scope in this order:

### Cut first

- Color synonyms.
- Partial location matching.
- Fancy styling.
- Extra seed scenarios.
- Database integration tests.
- Down migrations.

### Keep as long as possible

- Report creation.
- Report listing.
- Matching endpoint.
- Basic match reasons.
- Basic UI.
- README.
- Docker run instructions.

### Absolute minimum viable submission

If time is very limited:

- PostgreSQL table exists.
- Backend can create and list reports.
- Backend can return matches.
- Seed data demonstrates matching.
- README explains assumptions.
- UI can be extremely simple but should still show reports and matches.

---

## 33. Updated Definition of Done

The implementation is complete when:

- PostgreSQL starts successfully.
- Migrations execute successfully.
- Backend starts successfully.
- Frontend starts successfully.
- A user can submit a lost report.
- A user can submit a found report.
- Reports are persisted.
- A lost report can return matching found reports.
- A found report can return matching lost reports.
- Matches have numerical scores.
- Matches have confidence classifications.
- Matches explain why they matched.
- Low-scoring matches are filtered out.
- Missing optional fields do not crash the matcher.
- Matching tests pass.
- Seed data demonstrates the matcher.
- The application can be run using documented instructions.
- README explains assumptions, decisions, limitations, and AI usage.
- Screenshots show the running app.

---

## 34. Exact Edits to the Original Plan

If you prefer to keep your original document unchanged except for targeted edits, apply these changes:

### Edit 1 — Section 7.3: Location score

Replace exact-only location scoring with:

```text
same normalized location             = 1.0
one location contains the other      = 0.8
different                            = 0.0
```

Reason:

The assessment examples include fuzzy locations such as:

```text
library
near the library entrance
```

---

### Edit 2 — Section 7.4: Color score

Add small synonym groups:

```text
black = dark
gray = grey
blue = navy
```

Keep it optional and documented.

Reason:

The assessment examples include:

```text
black
dark
```

---

### Edit 3 — Section 7.5: Time score

Make time direction-aware.

Replace absolute-only scoring with:

```text
found after lost:
    <= 6 hours       = 1.0
    <= 24 hours      = 0.8
    <= 3 days        = 0.5
    <= 7 days        = 0.2
    > 7 days         = 0.0

found before lost:
    <= 6 hours before   = 0.5
    <= 24 hours before  = 0.2
    > 24 hours before   = 0.0
```

Reason:

A found item should usually be found after it was lost.

---

### Edit 4 — Section 10: Candidate selection

Change time window from:

```text
+/- 7 days
```

to:

For lost reports:

```text
found reports between lost_at - 24 hours and lost_at + 7 days
```

For found reports:

```text
lost reports between found_at - 7 days and found_at + 24 hours
```

---

### Edit 5 — Section 11: Matches API response

Return report details inside match response.

Replace:

```json
{
  "report_id": "uuid",
  "score": 0.87,
  "confidence": "strong",
  "reasons": []
}
```

with:

```json
{
  "score": 0.87,
  "confidence": "strong",
  "reasons": [],
  "report": {
    "id": "uuid",
    "type": "found",
    "title": "Dark backpack",
    "category": "backpack",
    "color": "dark",
    "location": "library entrance",
    "occurred_at": "2026-08-17T18:00:00+03:00"
  }
}
```

---

### Edit 6 — Section 13: Reports view

Remove or de-prioritize match count.

Instead of:

```text
Match count or link to matches
```

Use:

```text
View matches link/button
```

---

### Edit 7 — Section 16: Testing

Add tests for:

- partial location match
- color synonyms
- found before lost
- missing optional fields
- threshold filtering
- confidence classification

---

### Edit 8 — Section 18: Docker Compose

Add:

- PostgreSQL healthcheck
- backend depends on healthy PostgreSQL
- backend applies migrations on startup
- optional automatic seeding if database is empty

---

### Edit 9 — Section 19: README

Add assumptions for:

- direction-aware time scoring
- partial location matching
- color synonyms
- controlled category/location values
- missing fields contributing zero
- matches being suggestions, not verified claims

---

## 35. Final Recommendation

The original plan is already very good.

Do not rewrite it completely. Instead, update it with these key improvements:

1. Add normalization for category, color, and location.
2. Add partial location matching.
3. Add small color synonym groups.
4. Make time scoring direction-aware.
5. Return matched report details in the matches API.
6. Avoid match counts in the reports list.
7. Make migrations and seeding easy for Docker.
8. Prioritize unit tests for matching logic over heavy integration tests.
9. Add explicit time-cut decisions.
10. Make the README explicitly document assumptions and limitations.

These updates make the plan more realistic for the problem statement while keeping the system small, deterministic, and explainable.