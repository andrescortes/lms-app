-- CEFR A1 Learning Module — Unit 1 Subject Pronouns: core schema (FR-001).
-- Forward-only migration; existing migrations are immutable.
--
-- Identity & keys (research decision 3): content rows use stable TEXT slug
-- primary keys assigned by the seed migration (a1-u1, a1-u1-l1, a1-u1-l1-e1, ...).
-- user_id columns are plain TEXT with NO foreign key: users live in
-- gateway-auth's separate SQLite database while lms-core runs with
-- foreign_keys(ON). Foreign keys are used only within the new content tables.

CREATE TABLE IF NOT EXISTS units (
    id TEXT PRIMARY KEY,
    cefr_level TEXT NOT NULL,
    order_index INTEGER NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS lessons (
    id TEXT PRIMARY KEY,
    unit_id TEXT NOT NULL REFERENCES units(id),
    order_index INTEGER NOT NULL,
    title TEXT NOT NULL,
    theory_content_json TEXT NOT NULL,
    xp_reward INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS exercises (
    id TEXT PRIMARY KEY,
    lesson_id TEXT NOT NULL REFERENCES lessons(id),
    order_index INTEGER NOT NULL,
    type TEXT NOT NULL,
    prompt TEXT NOT NULL,
    payload_json TEXT NOT NULL,
    explanation TEXT NOT NULL,
    points INTEGER NOT NULL
);

-- One row per student per lesson; the persisted source of truth for the
-- catalog and summary screens. UNIQUE(user_id, lesson_id) is the identity;
-- completion upserts via INSERT ... ON CONFLICT(user_id, lesson_id) DO UPDATE
-- (research decision 9).
CREATE TABLE IF NOT EXISTS student_lesson_progress (
    user_id TEXT NOT NULL,
    lesson_id TEXT NOT NULL REFERENCES lessons(id),
    status TEXT NOT NULL,
    score INTEGER NOT NULL,
    xp_earned INTEGER NOT NULL,
    completed_at TEXT,
    UNIQUE(user_id, lesson_id)
);

-- Append-only record of one graded answer per student per exercise: insert
-- never update/delete. UNIQUE(user_id, exercise_id) enforces the one-graded-
-- submission policy at the storage layer (duplicate submit -> 409).
CREATE TABLE IF NOT EXISTS exercise_submissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id TEXT NOT NULL,
    lesson_id TEXT NOT NULL REFERENCES lessons(id),
    exercise_id TEXT NOT NULL REFERENCES exercises(id),
    answer_json TEXT NOT NULL,
    correct INTEGER NOT NULL,
    points_earned INTEGER NOT NULL,
    submitted_at TEXT NOT NULL,
    UNIQUE(user_id, exercise_id)
);
