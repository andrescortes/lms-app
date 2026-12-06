import { Component, computed, effect, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { ActivatedRoute, Router } from '@angular/router';
import { LessonExercise } from '../../core/models/learning.model';
import { LessonPlayerStore } from '../../core/store/lesson-player.store';
import {
  DragDropAnswer,
  DragDropSentenceComponent,
} from './components/drag-drop-sentence.component';
import { FeedbackBannerComponent } from './components/feedback-banner.component';
import {
  GuessTheWordComponent,
  HintLevel,
} from './components/guess-the-word.component';
import { LessonSummaryComponent } from './components/lesson-summary.component';
import {
  MatchingAnswer,
  MatchingPuzzleComponent,
} from './components/matching-puzzle.component';
import { TheoryCardsComponent } from './components/theory-cards.component';
import { LucideIconComponent } from './components/lucide-icon.component';

/** Server-stripped payload shapes (see `stripAnswerKey` in the handler). */
interface DragDropPayload {
  readonly words: string[];
  readonly slots: number;
}

interface MatchingPayload {
  readonly clues: string[];
}

interface GuessPayload {
  readonly clue: string;
  readonly hintFirst: string;
  readonly hintTip: string;
}

interface ChoicePayload {
  readonly options: string[];
}

function asRecord(payload: unknown): Record<string, unknown> | null {
  return typeof payload === 'object' && payload !== null
    ? (payload as Record<string, unknown>)
    : null;
}

function stringArray(value: unknown): string[] | null {
  return Array.isArray(value) && value.every((item) => typeof item === 'string')
    ? (value as string[])
    : null;
}

/** Per-exercise payload narrowing — `unknown` in, typed out, never `any`. */
function dragDropData(exercise: LessonExercise | null): DragDropPayload | null {
  if (exercise?.type !== 'drag_drop_sentence') {
    return null;
  }
  const payload = asRecord(exercise.payload);
  const words = payload === null ? null : stringArray(payload['words']);
  const slots = payload === null ? undefined : payload['slots'];
  if (words === null || typeof slots !== 'number') {
    return null;
  }
  return { words, slots };
}

function matchingData(exercise: LessonExercise | null): MatchingPayload | null {
  if (exercise?.type !== 'matching_puzzle') {
    return null;
  }
  const pairs = asRecord(exercise.payload)?.['pairs'];
  if (!Array.isArray(pairs)) {
    return null;
  }
  const clues = pairs
    .map((pair) => asRecord(pair)?.['clue'])
    .filter((clue): clue is string => typeof clue === 'string');
  return clues.length > 0 ? { clues } : null;
}

function guessData(exercise: LessonExercise | null): GuessPayload | null {
  if (exercise?.type !== 'guess_the_word') {
    return null;
  }
  const payload = asRecord(exercise.payload);
  if (payload === null) {
    return null;
  }
  const { clue, hintFirst, hintTip } = payload;
  if (
    typeof clue !== 'string' ||
    typeof hintFirst !== 'string' ||
    typeof hintTip !== 'string'
  ) {
    return null;
  }
  return { clue, hintFirst, hintTip };
}

function choiceData(exercise: LessonExercise | null): ChoicePayload | null {
  if (exercise?.type !== 'multiple_choice') {
    return null;
  }
  const options = stringArray(asRecord(exercise.payload)?.['options']);
  return options === null ? null : { options };
}

/**
 * Lesson player shell (T034): the three-stage flow theory → practice →
 * summary driven by `LessonPlayerStore`. Each practice exercise renders its
 * game by type; the feedback banner sits between exercises; a progress
 * indicator and step rail track the run. Games are keyed by exercise id so
 * consecutive exercises of the same type get a fresh board.
 */
@Component({
  selector: 'app-lesson-player',
  imports: [
    DragDropSentenceComponent,
    FeedbackBannerComponent,
    GuessTheWordComponent,
    LessonSummaryComponent,
    MatchingPuzzleComponent,
    TheoryCardsComponent,
    LucideIconComponent,
    MatButtonModule,
    MatProgressSpinnerModule,
  ],
  templateUrl: './lesson-player.component.html',
})
export class LessonPlayerComponent {
  protected readonly store = inject(LessonPlayerStore);

  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);

  protected readonly lesson = computed(() => this.store.lesson());
  protected readonly exercise = computed(() => this.store.currentExercise());

  /**
   * Single-element list so the practice template can `@for` over it and key
   * the board by exercise id: the game component is destroyed and rebuilt
   * whenever the exercise changes (including two consecutive exercises of
   * the same type), which resets per-board state like typed letters and
   * placed chips.
   */
  protected readonly practiceExercises = computed<LessonExercise[]>(() => {
    const current = this.store.currentExercise();
    return current === null ? [] : [current];
  });

  /** Games freeze while a submission is in flight or feedback is up. */
  protected readonly locked = computed(
    () => this.store.isSubmitting() || this.store.showFeedback()
  );

  protected readonly feedbackResult = computed(() => this.store.lastResult());

  /** Total XP for the summary: server summary when present, else points. */
  protected readonly summaryXp = computed(
    () => this.store.completedSummary()?.xpEarned ?? this.store.xpEarned()
  );

  protected readonly dragDrop = computed(() => dragDropData(this.exercise()));
  protected readonly matching = computed(() => matchingData(this.exercise()));
  protected readonly guess = computed(() => guessData(this.exercise()));
  protected readonly choice = computed(() => choiceData(this.exercise()));

  /** Selection for the `multiple_choice` fallback UI (never seeded). */
  protected readonly choiceIndex = signal<number | null>(null);

  constructor() {
    // Reset the fallback selection whenever the current exercise changes.
    effect(() => {
      this.exercise();
      this.choiceIndex.set(null);
    });
  }

  ngOnInit(): void {
    const lessonId = this.route.snapshot.paramMap.get('lessonId');
    if (lessonId !== null && lessonId !== this.store.lessonId()) {
      void this.store.loadLesson(lessonId);
    }
  }

  ngOnDestroy(): void {
    this.store.reset();
  }

  protected onDragDropSubmit(answer: DragDropAnswer): void {
    void this.store.submitAnswer(answer);
  }

  protected onMatchingSubmit(answer: MatchingAnswer): void {
    void this.store.submitAnswer(answer);
  }

  protected onGuessSubmit(word: string): void {
    void this.store.submitAnswer(word);
  }

  protected onHintUsed(_level: HintLevel): void {
    this.store.useHint();
  }

  protected onContinue(): void {
    void this.store.continueLesson();
  }

  protected selectChoice(index: number): void {
    if (!this.locked()) {
      this.choiceIndex.set(index);
    }
  }

  protected submitChoice(): void {
    const index = this.choiceIndex();
    if (index === null || this.locked()) {
      return;
    }
    void this.store.submitAnswer({ index });
  }

  /** Retry control for load/submit/complete errors. */
  protected onRetry(): void {
    const lessonId =
      this.store.lessonId() ?? this.route.snapshot.paramMap.get('lessonId');
    if (lessonId !== null) {
      void this.store.loadLesson(lessonId);
    }
  }

  /**
   * Continue-to-next-lesson: heads back to the learning area, where the
   * catalog (US2, route `learning`) lists the next lesson. Until that route
   * lands, the catch-all sends the student to the dashboard.
   */
  protected onNextLesson(): void {
    void this.router.navigate(['/learning']);
  }
}
