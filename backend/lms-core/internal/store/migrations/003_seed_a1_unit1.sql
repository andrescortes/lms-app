-- CEFR A1 Learning Module — Unit 1 Subject Pronouns: seed content (FR-003).
-- Forward-only migration; existing migrations are immutable.
--
-- Idempotent seed: fixed TEXT slug ids (a1-u1, a1-u1-l1, a1-u1-l1-e1, ...) and
-- INSERT OR IGNORE, so re-running is safe and content stays stable (research
-- decision 3). Schema and column names come from 002_learning_schema.sql.
--
-- Cardinality (data-model.md): 1 unit -> 2 lessons -> 12 exercises.
--   Lesson 1 (a1-u1-l1, xp_reward 50): 2 drag_drop_sentence, 2
--     matching_puzzle, 2 guess_the_word, 10 points each.
--   Lesson 2 (a1-u1-l2, xp_reward 75): six mixed exercises including review
--     of the singular pronouns, 10 points each.
-- Pinned clue examples authored at A1: Maria->She, The dog->It,
-- Carlos and I->We; "___ is my brother (Carlos)".

INSERT OR IGNORE INTO units (id, cefr_level, order_index, title, description) VALUES
    ('a1-u1', 'A1', 1, 'Subject Pronouns',
     'Learn I, you, he, she, it, we and they: the words that replace names in everyday English.');

INSERT OR IGNORE INTO lessons (id, unit_id, order_index, title, theory_content_json, xp_reward) VALUES
    ('a1-u1-l1', 'a1-u1', 1, 'Singular Pronouns (I, You, He, She, It)',
     '[{"pronoun":"I","spanish":"Yo","rule":"Use ''I'' to talk about yourself.","example":"I am a student."},{"pronoun":"You","spanish":"Tú","rule":"Use ''you'' for the person you are talking to.","example":"You are my friend."},{"pronoun":"He","spanish":"Él","rule":"Use ''he'' for one male person.","example":"He is my brother."},{"pronoun":"She","spanish":"Ella","rule":"Use ''she'' for one female person.","example":"She is my sister."},{"pronoun":"It","spanish":"Ello","rule":"Use ''it'' for animals and things.","example":"It is a dog."}]',
     50),
    ('a1-u1-l2', 'a1-u1', 2, 'Plural Pronouns & Review (We, You, They)',
     '[{"pronoun":"We","spanish":"Nosotros","rule":"Use ''we'' for a group that includes yourself.","example":"We are good friends."},{"pronoun":"You","spanish":"Ustedes","rule":"Use ''you'' for more than one person you are talking to (plural).","example":"You are students."},{"pronoun":"They","spanish":"Ellos","rule":"Use ''they'' for more than one person or thing.","example":"They are my friends."}]',
     75);

-- Lesson 1 exercises: singular subject pronouns (FR-003 seeded order).
INSERT OR IGNORE INTO exercises (id, lesson_id, order_index, type, prompt, payload_json, explanation, points) VALUES
    ('a1-u1-l1-e1', 'a1-u1-l1', 1, 'drag_drop_sentence',
     'Build the sentence: ''She is my sister.'' (Replace ''Maria'' with the correct pronoun.)',
     '{"words":["She","is","my","sister"],"slots":4,"correctOrder":["She","is","my","sister"]}',
     '''She'' replaces one female person, so Maria becomes ''She''. The singular subject pronouns are I, you, he, she and it.',
     10),
    ('a1-u1-l1-e2', 'a1-u1-l1', 2, 'drag_drop_sentence',
     'Build the sentence: ''He is my brother.'' (Replace ''Carlos'' with the correct pronoun.)',
     '{"words":["He","is","my","brother"],"slots":4,"correctOrder":["He","is","my","brother"]}',
     '''He'' replaces one male person, so Carlos becomes ''He''. Use ''she'' for one female and ''it'' for animals and things.',
     10),
    ('a1-u1-l1-e3', 'a1-u1-l1', 3, 'matching_puzzle',
     'Match each clue with the correct subject pronoun.',
     '{"pairs":[{"clue":"Maria","pronoun":"She"},{"clue":"The dog","pronoun":"It"},{"clue":"Carlos and I","pronoun":"We"}]}',
     'Maria is one female person (She), the dog is an animal (It), and Carlos and I together are ''We''. Every pair must match.',
     10),
    ('a1-u1-l1-e4', 'a1-u1-l1', 4, 'matching_puzzle',
     'Match each singular clue with its pronoun.',
     '{"pairs":[{"clue":"Carlos","pronoun":"He"},{"clue":"Ana","pronoun":"She"},{"clue":"The book","pronoun":"It"}]}',
     'Use ''He'' for one male person, ''She'' for one female person, and ''It'' for animals and things.',
     10),
    ('a1-u1-l1-e5', 'a1-u1-l1', 5, 'guess_the_word',
     'Type the missing pronoun: ___ is my brother (Carlos).',
     '{"targetWord":"HE","clue":"___ is my brother (Carlos)","hintFirst":"H","hintTip":"Used for a male."}',
     'The missing pronoun is ''He'', because Carlos is one male person.',
     10),
    ('a1-u1-l1-e6', 'a1-u1-l1', 6, 'guess_the_word',
     'Type the missing pronoun: ___ is my sister (Maria).',
     '{"targetWord":"SHE","clue":"___ is my sister (Maria)","hintFirst":"S","hintTip":"Used for a female."}',
     'The missing pronoun is ''She'', because Maria is one female person.',
     10);

-- Lesson 2 exercises: plural pronouns plus review of the singulars (FR-003).
INSERT OR IGNORE INTO exercises (id, lesson_id, order_index, type, prompt, payload_json, explanation, points) VALUES
    ('a1-u1-l2-e1', 'a1-u1-l2', 1, 'drag_drop_sentence',
     'Build the sentence: ''We are good friends.'' (Replace ''Carlos and I'' with the correct pronoun.)',
     '{"words":["We","are","good","friends"],"slots":4,"correctOrder":["We","are","good","friends"]}',
     '''We'' replaces a group that includes yourself, so Carlos and I become ''We''.',
     10),
    ('a1-u1-l2-e2', 'a1-u1-l2', 2, 'matching_puzzle',
     'Match each group of people with the correct pronoun.',
     '{"pairs":[{"clue":"Ana and Carlos","pronoun":"They"},{"clue":"You and Ana","pronoun":"You"},{"clue":"Maria and I","pronoun":"We"}]}',
     'Ana and Carlos are ''They'', the people you talk to are ''You'', and a group that includes yourself is ''We''.',
     10),
    ('a1-u1-l2-e3', 'a1-u1-l2', 3, 'guess_the_word',
     'Type the missing pronoun: ___ are my friends (Ana and Carlos).',
     '{"targetWord":"THEY","clue":"___ are my friends (Ana and Carlos)","hintFirst":"T","hintTip":"Used for more than one person or thing."}',
     'The missing pronoun is ''They'', because Ana and Carlos are more than one person.',
     10),
    ('a1-u1-l2-e4', 'a1-u1-l2', 4, 'drag_drop_sentence',
     'Review: build the sentence ''He is tall.'' (Replace ''Carlos'' with the correct singular pronoun.)',
     '{"words":["He","is","tall"],"slots":3,"correctOrder":["He","is","tall"]}',
     'Review: Carlos is one male person, so the singular pronoun ''He'' replaces his name.',
     10),
    ('a1-u1-l2-e5', 'a1-u1-l2', 5, 'matching_puzzle',
     'Review: match each singular clue with its pronoun.',
     '{"pairs":[{"clue":"Maria","pronoun":"She"},{"clue":"Carlos","pronoun":"He"},{"clue":"The cat","pronoun":"It"}]}',
     'Review: ''She'' for one female person, ''He'' for one male person, and ''It'' for animals and things.',
     10),
    ('a1-u1-l2-e6', 'a1-u1-l2', 6, 'guess_the_word',
     'Review: type the missing pronoun: ___ is a dog (the animal).',
     '{"targetWord":"IT","clue":"___ is a dog (the animal)","hintFirst":"I","hintTip":"Used for animals and things."}',
     'Review: the animal is ''It'', because ''it'' replaces animals and things.',
     10);