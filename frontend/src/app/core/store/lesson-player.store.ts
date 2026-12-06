import { computed, inject } from '@angular/core';
import { patchState, signalStore, withComputed, withMethods, withState } from '@ngrx/signals';
import { firstValueFrom } from 'rxjs';
import {
  LessonDetail,
  LessonExercise,
  ProgressSummary,
  SubmitResult,
} from '../models/learning.model';
import { LearningApiService } from '../services/learning-api.service';

/** Pinned lesson steps (FR-012): `theory | practice | summary`. */
export type LessonStep = 'theory' | 'practice' | 'summary';

interface LessonPlayerState {
  lessonId: string | null;
  lesson: LessonDetail | null;
  step: LessonStep;
  /** Index of the exercise currently being answered in the practice step. */
  exerciseIndex: number;
  /** Consecutive correct answers right now (spec Assumptions: display-only). */
  streak: number;
  /** Longest streak of the run; shown on the summary screen. */
  bestStreak: number;
  hintsUsed: number;
  /** Points earned from graded exercises so far (pointsEarned summed). */
  xpEarned: number;
  correctCount: number;
  isSubmitting: boolean;
  isCompleting: boolean;
  isLoading: boolean;
  error: string | null;
  /** Pinned submit result of the current exercise; non-null shows the banner. */
  lastResult: SubmitResult | null;
  /** Server progress summary returned by the complete endpoint. */
  completedSummary: ProgressSummary | null;
}

const initialState: LessonPlayerState = {
  lessonId: null,
  lesson: null,
  step: 'theory',
  exerciseIndex: 0,
  streak: 0,
  bestStreak: 0,
  hintsUsed: 0,
  xpEarned: 0,
  correctCount: 0,
  isSubmitting: false,
  isCompleting: false,
  isLoading: false,
  error: null,
  lastResult: null,
  completedSummary: null,
};

/**
 * Lesson player state (FR-012): step lifecycle (theory → practice → summary),
 * current exercise index, streak, hints used, XP earned and the computed
 * progress percentage. Submissions and completion go through
 * `LearningApiService`; grading always stays server-side (FR-006).
 *
 * Follows the `auth.store.ts` pattern: `signalStore` with
 * `withState`/`withComputed`/`withMethods`, `providedIn: 'root'`.
 */
export const LessonPlayerStore = signalStore(
  { providedIn: 'root' },
  withState(initialState),
  withComputed((store) => ({
    totalExercises: computed(() => store.lesson()?.exercises.length ?? 0),

    currentExercise: computed<LessonExercise | null>(() => {
      const exercises = store.lesson()?.exercises;
      if (exercises === undefined) {
        return null;
      }
      const index = store.exerciseIndex();
      return index >= 0 && index < exercises.length ? exercises[index] : null;
    }),

    /** Share of exercises fully passed; 100% once the summary is reached. */
    progressPercent: computed(() => {
      const total = store.lesson()?.exercises.length ?? 0;
      if (total === 0) {
        return 0;
      }
      return Math.min(100, Math.round((store.exerciseIndex() / total) * 100));
    }),

    /** Correct answers over all exercises, for the summary screen (FR-019). */
    accuracyPercent: computed(() => {
      const total = store.lesson()?.exercises.length ?? 0;
      if (total === 0) {
        return 0;
      }
      return Math.round((store.correctCount() / total) * 100);
    }),

    isLastExercise: computed(() => {
      const total = store.lesson()?.exercises.length ?? 0;
      return total > 0 && store.exerciseIndex() >= total - 1;
    }),

    /** True while the feedback banner shows for the current exercise. */
    showFeedback: computed(() => store.lastResult() !== null),
  })),
  withMethods((store) => {
    const api = inject(LearningApiService);

    return {
      /** Loads a lesson and starts a fresh run at the theory step (FR-012). */
      async loadLesson(lessonId: string): Promise<void> {
        patchState(store, { lessonId, isLoading: true, error: null });
        try {
          const lesson = await firstValueFrom(api.getLesson(lessonId));
          patchState(store, {
            lesson,
            isLoading: false,
            step: 'theory',
            exerciseIndex: 0,
            streak: 0,
            bestStreak: 0,
            hintsUsed: 0,
            xpEarned: 0,
            correctCount: 0,
            lastResult: null,
            completedSummary: null,
          });
        } catch {
          patchState(store, {
            isLoading: false,
            error: 'Could not load this lesson. Check your connection and try again.',
          });
        }
      },

      /** Theory → practice (FR-014 gate: only valid once the theory is done). */
      startPractice(): void {
        if (store.step() !== 'theory' || store.lesson() === null) {
          return;
        }
        patchState(store, { step: 'practice' });
      },

      /** Counts one revealed hint for the current guess-the-word exercise. */
      useHint(): void {
        patchState(store, { hintsUsed: store.hintsUsed() + 1 });
      },

      /**
       * Submits the current exercise's answer for server-side grading and
       * stores the pinned result fields (correct, explanation, correctAnswer,
       * pointsEarned). Guarded against double submissions: once an exercise
       * is graded (or a submission is in flight) further calls are no-ops —
       * the server would reject duplicates with 409 anyway (Edge Cases).
       */
      async submitAnswer(answer: unknown): Promise<SubmitResult | null> {
        const exercise = store.currentExercise();
        if (exercise === null || store.isSubmitting() || store.lastResult() !== null) {
          return null;
        }
        patchState(store, { isSubmitting: true, error: null });
        try {
          const result = await firstValueFrom(api.submitAttempt(exercise.id, answer));
          const streak = result.correct ? store.streak() + 1 : 0;
          patchState(store, {
            isSubmitting: false,
            lastResult: result,
            xpEarned: store.xpEarned() + result.pointsEarned,
            streak,
            bestStreak: Math.max(store.bestStreak(), streak),
            correctCount: store.correctCount() + (result.correct ? 1 : 0),
          });
          return result;
        } catch {
          patchState(store, {
            isSubmitting: false,
            error: 'Could not submit your answer. Please try again.',
          });
          return null;
        }
      },

      /**
       * After feedback: advances to the next exercise, or — on the last one —
       * completes the lesson (idempotent server-side) and moves to the summary
       * step. On a complete error the feedback stays up so Continue can retry.
       */
      async continueLesson(): Promise<void> {
        if (store.lastResult() === null || store.isCompleting()) {
          return;
        }
        const total = store.totalExercises();
        if (store.exerciseIndex() < total - 1) {
          patchState(store, {
            exerciseIndex: store.exerciseIndex() + 1,
            lastResult: null,
            error: null,
          });
          return;
        }
        const lessonId = store.lessonId();
        if (lessonId === null) {
          return;
        }
        patchState(store, { isCompleting: true, error: null });
        try {
          const summary = await firstValueFrom(api.completeLesson(lessonId));
          patchState(store, {
            isCompleting: false,
            step: 'summary',
            lastResult: null,
            completedSummary: summary,
            exerciseIndex: total,
          });
        } catch {
          patchState(store, {
            isCompleting: false,
            error: 'Could not finish the lesson. Please try again.',
          });
        }
      },

      /** Clears everything for a fresh run (navigating away and back). */
      reset(): void {
        patchState(store, initialState);
      },
    };
  })
);