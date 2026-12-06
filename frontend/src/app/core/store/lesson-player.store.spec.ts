import { TestBed } from '@angular/core/testing';
import { of, throwError } from 'rxjs';
import { LessonDetail, LessonExercise, ProgressSummary, SubmitResult } from '../models/learning.model';
import { LearningApiService } from '../services/learning-api.service';
import { LessonPlayerStore } from './lesson-player.store';

function makeExercise(id: string, orderIndex: number): LessonExercise {
  return {
    id,
    orderIndex,
    type: 'guess_the_word',
    prompt: `Type the missing pronoun for ${id}.`,
    payload: { clue: '___ is my brother (Carlos)', hintFirst: 'H', hintTip: 'Used for a male.' },
    points: 10,
  };
}

function makeLesson(exerciseCount = 6): LessonDetail {
  return {
    id: 'a1-u1-l1',
    title: 'Singular Pronouns (I, You, He, She, It)',
    xpReward: 50,
    theoryCards: [
      { pronoun: 'She', spanish: 'Ella', rule: "Use 'She' for one female person.", example: 'She is my sister.' },
    ],
    exercises: Array.from({ length: exerciseCount }, (_, i) => makeExercise(`a1-u1-l1-e${i + 1}`, i + 1)),
  };
}

function submitResult(overrides: Partial<SubmitResult> = {}): SubmitResult {
  return {
    correct: true,
    explanation: "'She' replaces one female person, so Maria becomes 'She'.",
    correctAnswer: ['She', 'is', 'my', 'sister'],
    pointsEarned: 10,
    ...overrides,
  };
}

describe('LessonPlayerStore', () => {
  let api: {
    getLesson: ReturnType<typeof vi.fn>;
    submitAttempt: ReturnType<typeof vi.fn>;
    completeLesson: ReturnType<typeof vi.fn>;
  };
  let store: InstanceType<typeof LessonPlayerStore>;

  beforeEach(() => {
    api = {
      getLesson: vi.fn(),
      submitAttempt: vi.fn(),
      completeLesson: vi.fn(),
    };
    TestBed.configureTestingModule({
      providers: [{ provide: LearningApiService, useValue: api }],
    });
    store = TestBed.inject(LessonPlayerStore);
  });

  it('starts at the theory step with empty counters (FR-012)', () => {
    expect(store.step()).toBe('theory');
    expect(store.exerciseIndex()).toBe(0);
    expect(store.streak()).toBe(0);
    expect(store.bestStreak()).toBe(0);
    expect(store.hintsUsed()).toBe(0);
    expect(store.xpEarned()).toBe(0);
    expect(store.progressPercent()).toBe(0);
    expect(store.lastResult()).toBeNull();
    expect(store.currentExercise()).toBeNull();
  });

  it('loadLesson fetches the lesson and opens the theory step', async () => {
    api.getLesson.mockReturnValue(of(makeLesson()));
    await store.loadLesson('a1-u1-l1');

    expect(api.getLesson).toHaveBeenCalledWith('a1-u1-l1');
    expect(store.lesson()?.id).toBe('a1-u1-l1');
    expect(store.step()).toBe('theory');
    expect(store.totalExercises()).toBe(6);
    expect(store.progressPercent()).toBe(0);
    expect(store.error()).toBeNull();
  });

  it('loadLesson surfaces a load error without a lesson', async () => {
    api.getLesson.mockReturnValue(throwError(() => new Error('boom')));
    await store.loadLesson('missing-lesson');

    expect(store.lesson()).toBeNull();
    expect(store.step()).toBe('theory');
    expect(store.error()).toBeTruthy();
  });

  it('startPractice moves theory → practice, and is locked before a lesson loads', async () => {
    store.startPractice();
    expect(store.step()).toBe('theory');

    api.getLesson.mockReturnValue(of(makeLesson()));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();
    expect(store.step()).toBe('practice');
    expect(store.currentExercise()?.id).toBe('a1-u1-l1-e1');
  });

  it('submitAnswer wires the exercise id and answer and stores the pinned result fields', async () => {
    api.getLesson.mockReturnValue(of(makeLesson()));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();

    const result = submitResult();
    api.submitAttempt.mockReturnValue(of(result));
    const returned = await store.submitAnswer({ slots: ['She', 'is', 'my', 'sister'] });

    expect(api.submitAttempt).toHaveBeenCalledWith('a1-u1-l1-e1', {
      slots: ['She', 'is', 'my', 'sister'],
    });
    expect(returned).toBe(result);
    // The pinned response fields land in state verbatim (FR-006, SC-002).
    expect(store.lastResult()).toEqual({
      correct: true,
      explanation: "'She' replaces one female person, so Maria becomes 'She'.",
      correctAnswer: ['She', 'is', 'my', 'sister'],
      pointsEarned: 10,
    });
    expect(store.showFeedback()).toBe(true);
    expect(store.xpEarned()).toBe(10);
    expect(store.streak()).toBe(1);
    expect(store.bestStreak()).toBe(1);
    expect(store.correctCount()).toBe(1);
    expect(store.isSubmitting()).toBe(false);
  });

  it('counts consecutive correct answers as a streak and resets it on a miss', async () => {
    api.getLesson.mockReturnValue(of(makeLesson()));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();

    api.submitAttempt.mockReturnValue(of(submitResult()));
    await store.submitAnswer('a');
    await store.submitAnswer('b'); // guarded: feedback already up, no second call
    expect(api.submitAttempt).toHaveBeenCalledTimes(1);

    await store.continueLesson();
    api.submitAttempt.mockReturnValue(of(submitResult()));
    await store.submitAnswer('c');
    expect(store.streak()).toBe(2);
    expect(store.bestStreak()).toBe(2);

    await store.continueLesson();
    api.submitAttempt.mockReturnValue(
      of(submitResult({ correct: false, pointsEarned: 0, correctAnswer: 'x' }))
    );
    await store.submitAnswer('d');
    expect(store.streak()).toBe(0);
    expect(store.bestStreak()).toBe(2);
    expect(store.xpEarned()).toBe(20); // only the two correct answers earned points
  });

  it('useHint increments the hints-used counter', () => {
    store.useHint();
    store.useHint();
    expect(store.hintsUsed()).toBe(2);
  });

  it('computes the progress percentage from the exercise index', async () => {
    api.getLesson.mockReturnValue(of(makeLesson(6)));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();
    api.submitAttempt.mockReturnValue(of(submitResult()));

    await store.submitAnswer('one');
    await store.continueLesson();
    await store.submitAnswer('two');
    await store.continueLesson();
    await store.submitAnswer('three');
    await store.continueLesson();

    expect(store.exerciseIndex()).toBe(3);
    expect(store.progressPercent()).toBe(50);
  });

  it('continue advances to the next exercise and clears the feedback', async () => {
    api.getLesson.mockReturnValue(of(makeLesson()));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();
    api.submitAttempt.mockReturnValue(of(submitResult()));

    await store.submitAnswer('answer');
    await store.continueLesson();

    expect(store.exerciseIndex()).toBe(1);
    expect(store.lastResult()).toBeNull();
    expect(store.showFeedback()).toBe(false);
    expect(store.currentExercise()?.id).toBe('a1-u1-l1-e2');
    expect(store.progressPercent()).toBe(17); // 1 of 6 exercises passed
  });

  it('completes the lesson on the last exercise and moves to the summary step', async () => {
    const summary: ProgressSummary = {
      lessonId: 'a1-u1-l1',
      status: 'COMPLETED',
      score: 60,
      xpEarned: 110,
      completedAt: '2026-12-06T10:00:00Z',
    };
    api.getLesson.mockReturnValue(of(makeLesson()));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();
    api.submitAttempt.mockReturnValue(of(submitResult()));
    api.completeLesson.mockReturnValue(of(summary));

    // Play through all six exercises.
    for (let i = 0; i < 6; i += 1) {
      await store.submitAnswer(`answer-${i}`);
      await store.continueLesson();
    }

    expect(api.completeLesson).toHaveBeenCalledTimes(1);
    expect(api.completeLesson).toHaveBeenCalledWith('a1-u1-l1');
    expect(store.step()).toBe('summary');
    expect(store.completedSummary()).toEqual(summary);
    expect(store.exerciseIndex()).toBe(6);
    expect(store.progressPercent()).toBe(100);
    expect(store.accuracyPercent()).toBe(100);
    expect(store.bestStreak()).toBe(6);
  });

  it('keeps the feedback up and stays in practice when completion fails (retry)', async () => {
    api.getLesson.mockReturnValue(of(makeLesson(1)));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();
    api.submitAttempt.mockReturnValue(of(submitResult()));
    api.completeLesson.mockReturnValue(throwError(() => new Error('offline')));

    await store.submitAnswer('answer');
    await store.continueLesson();

    expect(store.step()).toBe('practice');
    expect(store.lastResult()).not.toBeNull();
    expect(store.error()).toBeTruthy();

    // Retry succeeds — completing is idempotent server-side.
    api.completeLesson.mockReturnValue(
      of({
        lessonId: 'a1-u1-l1',
        status: 'COMPLETED',
        score: 10,
        xpEarned: 60,
        completedAt: '2026-12-06T10:05:00Z',
      })
    );
    await store.continueLesson();
    expect(store.step()).toBe('summary');
    expect(store.error()).toBeNull();
  });

  it('refuses a second submission for the same exercise (duplicate guard)', async () => {
    api.getLesson.mockReturnValue(of(makeLesson()));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();
    api.submitAttempt.mockReturnValue(of(submitResult()));

    await store.submitAnswer('first');
    const second = await store.submitAnswer('second');

    expect(api.submitAttempt).toHaveBeenCalledTimes(1);
    expect(second).toBeNull();
  });

  it('sets an error and keeps playing when a submission fails', async () => {
    api.getLesson.mockReturnValue(of(makeLesson()));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();
    api.submitAttempt.mockReturnValue(throwError(() => new Error('boom')));

    const result = await store.submitAnswer('answer');

    expect(result).toBeNull();
    expect(store.lastResult()).toBeNull();
    expect(store.error()).toBeTruthy();
    expect(store.isSubmitting()).toBe(false);

    // The exercise is still playable after a failed submission.
    api.submitAttempt.mockReturnValue(of(submitResult()));
    const retry = await store.submitAnswer('answer');
    expect(retry).not.toBeNull();
  });

  it('reset clears the run back to the initial state', async () => {
    api.getLesson.mockReturnValue(of(makeLesson()));
    await store.loadLesson('a1-u1-l1');
    store.startPractice();
    api.submitAttempt.mockReturnValue(of(submitResult()));
    await store.submitAnswer('answer');

    store.reset();

    expect(store.step()).toBe('theory');
    expect(store.lesson()).toBeNull();
    expect(store.lessonId()).toBeNull();
    expect(store.exerciseIndex()).toBe(0);
    expect(store.lastResult()).toBeNull();
    expect(store.xpEarned()).toBe(0);
  });
});