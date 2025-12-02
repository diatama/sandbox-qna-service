## 4.5 Q&A Service

Lightweight Q&A / forum service for event-based applications. Provides question submission, moderation, answering, and real-time vote counts (via Redis). Built in Go with Fiber; exposes a JSON REST API on port 3005.

---

## Table of contents

- Overview
- Technology stack
- API Endpoints
- Database schema (summary)
- Events (published & consumed)
- Business logic (rate limiting & moderation)
- Environment & running locally
- Troubleshooting & notes

---

## Overview

Service responsibility:

- Host a forum for event attendees to submit questions
- Support moderation (admin) workflows: approve/reject/display/answer/hide
- Track and expose likes/votes counts (Redis for real-time counts)
- Provide live list endpoints for event displays

Port: 3005

## Technology stack

- Runtime: Go 1.24
- Framework: Fiber
- Database: MySQL 8
- Cache / realtime counts: Redis
- Language: Go

## API Endpoints

All endpoints are prefixed with `/api/v1`.

```
POST   /api/v1/questions                  - Submit question ✓
GET    /api/v1/questions                  - List questions (with filters)
GET    /api/v1/questions/:id              - Get question detail ✓
PUT    /api/v1/questions/:id              - Update question 
DELETE /api/v1/questions/:id              - Delete question ✓
PATCH  /api/v1/questions/:id/status       - Moderate question (admin) ✓
POST   /api/v1/questions/:id/answer       - Answer question (admin) ✓
GET    /api/v1/events/:id/questions       - List questions by event (pagination)
GET    /api/v1/questions/live/:event_id   - Live display
```

Notes:

- Endpoints for likes were considered but are optional depending on whether you want a separate likes table vs purely Redis counts. The canonical schema below includes `question_likes` for per-user like tracking.

## Database schema (summary)

Core tables (SQL snippet):

```sql
-- Questions table
CREATE TABLE questions (
    question_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL,
    user_id UUID NOT NULL,
    content TEXT NOT NULL CHECK (char_length(content) <= 500),
    is_anonymous BOOLEAN DEFAULT FALSE,
    status ENUM('reject', 'displayed', 'answered', 'hidden', 'pending') DEFAULT 'pending',
    likes_count INT DEFAULT 0 CHECK (likes_count >= 0),
    answer TEXT,
    answered_by UUID,
    answered_at TIMESTAMP,
    moderated_by UUID,
    moderated_at TIMESTAMP,
    moderation_notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    displayed_at TIMESTAMP
);

-- Question likes table
CREATE TABLE question_likes (
    like_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID NOT NULL REFERENCES questions(question_id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (question_id, user_id)
);

-- Question categories (optional)
CREATE TABLE question_categories (
    category_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL,
    name VARCHAR(100) NOT NULL,
    color VARCHAR(7),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE question_category_mapping (
    question_id UUID NOT NULL REFERENCES questions(question_id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES question_categories(category_id) ON DELETE CASCADE,
    PRIMARY KEY (question_id, category_id)
);

-- Rate limiting table
CREATE TABLE question_rate_limits (
    user_id UUID NOT NULL,
    event_id UUID NOT NULL,
    question_count INT DEFAULT 0,
    last_reset TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, event_id)
);

-- Indexes
CREATE INDEX idx_questions_event ON questions(event_id);
CREATE INDEX idx_questions_status ON questions(status);
CREATE INDEX idx_questions_created ON questions(created_at DESC);
CREATE INDEX idx_questions_likes ON questions(likes_count DESC);
CREATE INDEX idx_question_likes_question ON question_likes(question_id);
CREATE INDEX idx_question_likes_user ON question_likes(user_id);

```

Indexes are recommended on `event_id`, `status`, `created_at`, and `likes_count` for fast filtering and leaderboard queries.

If you use Redis for real-time vote counts, keep the canonical count in MySQL and increment/decrement in Redis for display; persist periodically or use the likes table as the source of truth.

## Events Published

The service publishes domain events (useful for analytics, notifications, or wired UIs).

Example events:

```json
// Question submitted
{
	"event": "question.submitted",
	"data": {
		"question_id": "uuid",
		"event_id": "uuid",
		"user_id": "uuid",
		"content": "string",
		"is_anonymous": false,
		"timestamp": "ISO8601"
	}
}

// Question moderated
{
	"event": "question.moderated",
	"data": {
		"question_id": "uuid",
		"status": "displayed",
		"moderated_by": "admin_user_id",
		"timestamp": "ISO8601"
	}
}

// Question liked
{
	"event": "question.liked",
	"data": {
		"question_id": "uuid",
		"user_id": "uuid",
		"new_likes_count": 15,
		"timestamp": "ISO8601"
	}
}

// Question answered
{
	"event": "question.answered",
	"data": {
		"question_id": "uuid",
		"answer": "string",
		"answered_by": "user_id",
		"timestamp": "ISO8601"
	}
}
```

## Events Consumed

The service can also consume event streams to enable or restrict submission/visibility.

```json
// Listen to registration status
{ "event": "registration.confirmed", "handler": "allowQuestionSubmission" }

// Listen to event status changes
{ "event": "event.status.changed", "handler": "updateQuestionPermissions" }
```

## Business logic

Rate limiting and content moderation are key for production readiness.

Rate limiting (example):

```js
// Max 5 questions per user per event
const MAX_QUESTIONS_PER_EVENT = 5;
const RATE_LIMIT_WINDOW = 24 * 60 * 60 * 1000; // 24 hours

async function checkRateLimit(user_id, event_id) {
	const limit = await getRateLimit(user_id, event_id);
	if (limit.question_count >= MAX_QUESTIONS_PER_EVENT) {
		throw new Error('Question limit exceeded');
	}
	await incrementQuestionCount(user_id, event_id);
}
```

Content moderation (example):

```js
// Bad words filter
const badWords = ['kata1', 'kata2', 'kata3'];
function containsBadWords(content) {
	return badWords.some(word => content.toLowerCase().includes(word));
}

// Auto-moderate jika mengandung kata terlarang
if (containsBadWords(content)) {
	status = 'reject'; // Require manual review
}
```

Tips:

- Make moderation actions auditable (who moderated, when, notes).
- Consider using a small ML or third-party moderation API for production profanity detection.

## Environment variables

The service reads configuration from environment variables. Example:

- `PORT` (default: 3005)
- `DB_DSN` — MySQL DSN, e.g. `user:pass@tcp(host:3306)/dbname?parseTime=true`
- `REDIS_ADDR` — e.g. `localhost:6379`
- `REDIS_PASS`
- `REDIS_DB` — integer
- `JWT_SECRET` (if you use JWT for auth)

### Example .env

```
PORT=3005
DB_DSN=root:password@tcp(127.0.0.1:3306)/qna_service?parseTime=true
REDIS_ADDR=127.0.0.1:6379
REDIS_PASS=
REDIS_DB=0
```
