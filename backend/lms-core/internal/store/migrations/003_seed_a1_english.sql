-- Seed: English A1 course, Unit 1 only (Slice 1 of the vertical plan).
-- Full A1 seed (Units 2-6) arrives in Slice 4.

INSERT OR IGNORE INTO courses (id, code, title, description, language, cefr_level) VALUES
    ('en-a1', 'ENGLISH-A1', 'English A1 — Foundations',
     'Start your English journey: greetings, basics and everyday expressions.',
     'en', 'A1');

INSERT OR IGNORE INTO units (id, course_id, title, description, order_index) VALUES
    ('en-a1-u1', 'en-a1', 'Unit 1 · Greetings & Introductions',
     'Say hello, introduce yourself and talk about where you are from.', 1);

INSERT OR IGNORE INTO lessons (id, unit_id, title, lesson_type, order_index) VALUES
    ('en-a1-u1-l1', 'en-a1-u1', 'Hello! Greetings around the world', 'content', 1),
    ('en-a1-u1-l2', 'en-a1-u1', 'Introducing yourself: name, origin and job', 'content', 2),
    ('en-a1-u1-l3', 'en-a1-u1', 'The verb to be: am / is / are', 'content', 3),
    ('en-a1-u1-l4', 'en-a1-u1', 'The alphabet and spelling your name', 'content', 4);
