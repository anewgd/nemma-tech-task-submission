# LostFound — University Lost & Found Matcher

A small university lost-and-found application that identifies potential matches between lost-item and found-item reports using deterministic weighted scoring.

---

## Quick Start

```bash
docker compose up --build
```

Then open [http://localhost:5173](http://localhost:5173) in your browser.

The backend automatically applies database migrations and seeds demo data on first start.

---

## Architecture

```
Frontend (React + TypeScript)     → http://localhost:5173
        |
        | REST/JSON
        ▼
Backend (Go)                       → http://localhost:8080
        |
        | SQL + pg_trgm
        ▼
PostgreSQL                         → localhost:5432
```

The system is intentionally simple: a single Go service, one PostgreSQL table, and a React single-page app. No microservices, no event queues, no caching layer.

---

## How Matching Works

Matches are calculated **dynamically** — there is no persistent match table. When you request matches for a report, the system:

1. Loads the source report.
2. Fetches candidates of the opposite type within a direction-aware time window.
3. Calculates a weighted similarity score for each candidate.
4. Generates human-readable explanations from the same signals used to score.
5. Filters out scores below 0.40.
6. Returns results sorted by score descending.

### Scoring Signals and Weights

| Signal           | Weight | Description |
|------------------|-------:|-------------|
| Text similarity  | 30%    | PostgreSQL `pg_trgm` trigram similarity on combined title+description |
| Category         | 25%    | Exact match on normalized category string |
| Location         | 20%    | Exact or partial (contains) match on normalized location |
| Color            | 15%    | Exact or synonym-group match on normalized color |
| Time proximity   | 10%    | Direction-aware time delta scoring |

### Match Classification

| Score  | Classification |
|--------|---------------|
| ≥ 0.80 | Strong match   |
| ≥ 0.60 | Possible match |
| ≥ 0.40 | Weak match     |
| < 0.40 | Not shown      |

---

## Assumptions

**What constitutes a potential match:**
- A report of the opposite type (lost matches found, found matches lost)
- Not deleted
- Within a direction-aware time window
- Weighted score ≥ 0.40

**Category matching:**
- Exact string match after normalization (trim, lowercase, collapse whitespace)
- The `other` category scores 0.0 even when both reports use it — it carries no useful matching signal

**Location matching:**
- Exact match: score = 1.0
- One location contains the other (e.g. "library" ∈ "library entrance"): score = 0.8
- Different: score = 0.0
- Contains-check only applied when the shorter string has ≥ 3 characters

**Color matching (synonym groups):**
- `black` ↔ `dark`
- `gray` ↔ `grey`
- `blue` ↔ `navy`
- Missing color contributes 0.0 — does not crash the matcher

**Time scoring (direction-aware):**

When found_at ≥ lost_at (expected ordering):
- ≤ 6 hours: 1.0
- ≤ 24 hours: 0.8
- ≤ 3 days: 0.5
- ≤ 7 days: 0.2
- > 7 days: 0.0

When found_at < lost_at (unusual — allows for approximation errors):
- ≤ 6 hours before: 0.5
- ≤ 24 hours before: 0.2
- > 24 hours before: 0.0

**Candidate time window:**
- For a lost report: found reports from `lost_at - 24h` to `lost_at + 7 days`
- For a found report: lost reports from `found_at - 7 days` to `found_at + 24h`

**Text similarity:**
- PostgreSQL `pg_trgm` `similarity()` on lowercased combined text
- Score = max(title-only similarity, full text similarity) to prevent a long description from drowning out a similar title
- The pg_trgm similarity values are returned from the database query; final scoring happens in Go

**Missing optional fields:**
- Missing color → color score = 0.0
- Missing description → text score uses title only
- Missing fields do not cause errors

**Matches are suggestions, not verified claims.** No authentication or claim workflow is implemented.

---

## Text Similarity Approach

The application uses PostgreSQL's `pg_trgm` extension for trigram-based text similarity. This was chosen because:

1. It requires no external service or ML model
2. It is deterministic and auditable
3. It handles small typos and partial matches naturally
4. It is computed in the database alongside filtering, avoiding N+1 queries

The query returns both title-only similarity and full text similarity. The final text score is `max(title_sim, text_sim)`, so a very similar title is not hurt by a different description.

---

## Technical Decisions

**Deterministic Weighted Scoring vs ML Models**
Deterministic scoring makes matches fully explainable, auditable, and reproducible. A reviewer or user can see exactly why two reports scored a certain percentage. ML models produce opaque scores that are harder to explain, require training datasets, and introduce external service dependencies without meaningful benefit for structured attribute matching at this scale.

**Dynamic Match Evaluation vs Stored Matches**
Matches are calculated on-demand rather than stored in a persistent join table. This avoids cache invalidation complexity when scoring rules or weights change, and ensures that newly submitted reports immediately reflect in match results without background batch jobs or event pipelines.

**In-Database Pre-filtering & Trigram Calculation**
Time-window filtering and text trigram similarity calculations are pushed directly to PostgreSQL using GIN indexes (`gin_trgm_ops`). This minimizes data transfer over the wire and avoids loading irrelevant records into application memory, while keeping the final signal weighting in Go.

**Decoupled Scoring Domain Layer**
The scoring and explanation logic is designed as a pure Go package with no database or HTTP dependencies. This architectural separation makes the core matching rules deterministic, isolated from I/O failures, and 100% testable via unit and BDD test suites.

---

## API

| Method | Path                          | Description              |
|--------|-------------------------------|--------------------------|
| GET    | `/healthz`                    | Health check             |
| POST   | `/api/reports`                | Create report            |
| GET    | `/api/reports`                | List reports (optional `?type=lost\|found`) |
| GET    | `/api/reports/{id}`           | Get single report        |
| GET    | `/api/reports/{id}/matches`   | Get matches for report   |

### Example match response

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
        "Found 4 hour(s) after reported lost",
        "Title/description text is highly similar"
      ],
      "report": {
        "id": "uuid",
        "type": "found",
        "title": "Dark backpack",
        "category": "backpack",
        "color": "dark",
        "location": "library entrance",
        "occurred_at": "2026-08-17T18:00:00Z"
      }
    }
  ]
}
```

---

## Running Tests

Run all unit and Ginkgo BDD tests:

```bash
cd backend
go test ./... -v
```

Tests cover:
- **Scoring & Matching (Unit & Ginkgo BDD)**:
  - Strong match (score ≥ 0.80)
  - Weak/non-match (score < 0.40)
  - Different categories & 'other' category rules
  - Partial location matches (table-driven)
  - Color synonyms (black/dark, gray/grey, blue/navy)
  - Missing optional fields & panic safety
  - Direction-aware time scoring & symmetry
  - Threshold filtering & confidence classification
- **Explanations & Reasons (Unit)**:
  - Signal-derived human-readable reason strings
- **Validation & Models (Unit)**:
  - Input normalization, string trimming, lowercase conversion, length limits, date validation
- **HTTP Handlers (Ginkgo BDD)**:
  - Route handlers (POST /api/reports, GET /api/reports, GET /api/reports/:id, GET /api/reports/:id/matches)
  - 201/400/404 HTTP status codes and JSON error responses
  - Mock service layer isolation and early 404 guards

---

## Not Implemented

The following are intentionally out of scope:

- Authentication / user accounts
- Notifications
- Chat between users
- Image upload or recognition
- Claim / verification workflows
- Admin dashboard
- Real-time matching
- Production deployment infrastructure

---

## Future Improvements

- **Semantic embeddings**: Replace trigram similarity with sentence embeddings for better semantic matching ("backpack" ≈ "rucksack")
- **Image support**: Allow photo upload; use image similarity for an additional matching signal
- **Better location modeling**: Integrate a campus map with spatial queries (PostGIS) instead of string matching
- **User accounts**: Allow reporters to receive email notifications when a match is found
- **Claim workflow**: Verified claim/handoff process with status tracking
- **Feedback-driven ranking**: Learn from user confirmations to improve scoring weights
- **Search and pagination**: Full-text search and paginated results as data grows
- **Saved matches**: Persist matches and notify users of new matches on existing reports

---

## AI Usage & Methodology

AI tools were used throughout the planning, critique, and implementation phases:

1. **Initial Brainstorming & Planning (OpenAI ChatGPT)**:
   - Used to explore initial architectural approaches and draft the baseline implementation plan given the requirements and time constraint.

2. **Plan Critique & Enhancement (Qwen 3.8-max)**:
   - Used to review and critique the initial plan, identifying edge cases and proposing concrete improvements:
     - Direction-aware time window and delta scoring (partial credit for found-before-lost)
     - Partial location matching rules (contains substring matching)
     - Color synonym clusters (`black` ↔ `dark`, `gray` ↔ `grey`, `blue` ↔ `navy`)
     - `other` category scoring exception (0.0 score)
     - Returning full report objects in the match response to eliminate redundant round-trips
     - Test-driven matching strategy covering critical edge cases

3. **Implementation & Pair Programming (Google Antigravity)**:
   - Scaffolded project structure, Docker Compose, and SQL schema
   - Implemented Go backend (repository, service, handlers, scoring engine, migrations runner)
   - Refactored database access to `sqlc`, validation to `ozzo-validation`, and UUIDs to `google/uuid`
   - Built React + TypeScript frontend with monochrome vector icon system and dark UI
   - Wrote unit test suites and Ginkgo BDD specs ensuring 100% test coverage for matching and API handlers
