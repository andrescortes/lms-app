import { CEFRCode } from './auth.model';

// Pinned exercise types (FR-002); `multiple_choice` is the fallback type.
export type ExerciseType =
  'drag_drop_sentence' | 'matching_puzzle' | 'guess_the_word' | 'multiple_choice';

// Persisted student lesson progress status.
export type LessonStatus = 'IN_PROGRESS' | 'COMPLETED';

// One flashcard in a lesson's theory content.
export interface TheoryCard {
  pronoun: string;
  spanish: string;
  rule: string;
  example: string;
}

// A lesson within a catalog unit, carrying the student's persisted progress.
export interface UnitLesson {
  id: string;
  orderIndex: number;
  title: string;
  xpReward: number;
  completed: boolean;
  // Null until the first graded submission for the lesson.
  score: number | null;
}

// A catalog unit with its lessons in order (GET /api/learning/units).
export interface Unit {
  id: string;
  cefrLevel: CEFRCode;
  orderIndex: number;
  title: string;
  description: string;
  lessons: UnitLesson[];
}

// A student-facing exercise; answer keys and grading data are stripped (FR-005).
export interface LessonExercise {
  id: string;
  orderIndex: number;
  type: ExerciseType;
  prompt: string;
  // Type-specific content (word bank, pairs, options); narrowed by `type`
  // at the call site, never `any` (FR-022).
  payload: unknown;
  points: number;
}

// Lesson theory plus exercises in seeded order
// (GET /api/learning/lessons/{lessonId}).
export interface LessonDetail {
  id: string;
  title: string;
  xpReward: number;
  theoryCards: TheoryCard[];
  exercises: LessonExercise[];
}

// Pinned submit response (FR-006).
export interface SubmitResult {
  correct: boolean;
  // Grammar explanation, returned on every submission, right or wrong.
  explanation: string;
  // Revealed after grading; shape depends on the exercise type.
  correctAnswer: unknown;
  pointsEarned: number;
}

// Updated progress summary from lesson completion
// (POST /api/learning/lessons/{lessonId}/complete).
export interface ProgressSummary {
  lessonId: string;
  status: LessonStatus;
  score: number;
  xpEarned: number;
  // ISO-8601 timestamp; null while the lesson is IN_PROGRESS.
  completedAt: string | null;
}
