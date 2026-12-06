import { Component, computed, input, output, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { LucideIconComponent } from './lucide-icon.component';

/** Pinned A1 subject pronouns (spec Verbatim Constraints) — the tile pool. */
export const PINNED_PRONOUNS: readonly string[] = ['I', 'You', 'He', 'She', 'It', 'We', 'They'];

/** One committed clue → pronoun pairing. */
export interface Pairing {
  readonly clue: string;
  readonly pronoun: string;
}

/** Pinned answer shape for `matching_puzzle` (grading contract). */
export interface MatchingAnswer {
  readonly pairs: Pairing[];
}

/** Fisher–Yates shuffle so the pronoun column is not always alphabetical. */
function shuffled<T>(items: readonly T[]): T[] {
  const copy = [...items];
  for (let i = copy.length - 1; i > 0; i -= 1) {
    const j = Math.floor(Math.random() * (i + 1));
    [copy[i], copy[j]] = [copy[j], copy[i]];
  }
  return copy;
}

/**
 * Matching game (FR-016): clue tiles are paired with pronoun tiles by tap —
 * tap a clue, then tap a pronoun; the pair locks (snaps) visually. Reusing a
 * pronoun releases its previous pairing, and tapping a paired clue unlocks
 * it, so incorrect combinations reset with a live-region announcement.
 *
 * Per-attempt correctness is never graded in the browser (FR-006 and the
 * spec non-goal "no client-side grading or answer-key exposure"): the server
 * strips pronouns from the payload (FR-005) and returns the verdict with the
 * explanation and the correct-answer reveal in the feedback banner. The
 * component therefore locks *candidate* pairings and emits the full result
 * through `submit` for server-side grading.
 *
 * All tiles are buttons, so the game is fully keyboard operable (FR-021).
 */
@Component({
  selector: 'app-matching-puzzle',
  imports: [LucideIconComponent, MatButtonModule],
  templateUrl: './matching-puzzle.component.html',
})
export class MatchingPuzzleComponent {
  /** Clue texts from the exercise payload (`pairs[].clue`). */
  readonly clues = input.required<string[]>();

  /** Pronoun tile pool; defaults to the pinned A1 pronoun set. */
  readonly pronouns = input<string[]>([...PINNED_PRONOUNS]);

  /** True while a submission is in flight or feedback is showing. */
  readonly locked = input(false);

  /** Emits the full pairing in clue order for server-side grading. */
  readonly submit = output<MatchingAnswer>();

  /** Id (clue text) of the clue selected for pairing. */
  readonly selectedClue = signal<string | null>(null);

  /** Committed pairings so far. */
  readonly pairings = signal<readonly Pairing[]>([]);

  /** Live-region text for ARIA announcements (FR-021). */
  readonly announcement = signal('');

  /** Pronoun tiles, shuffled once from the input pool. */
  protected readonly tiles = signal<string[]>([]);

  readonly pairedClues = computed(() => new Set(this.pairings().map((p) => p.clue)));

  readonly usedPronouns = computed(() => new Set(this.pairings().map((p) => p.pronoun)));

  readonly isComplete = computed(() =>
    this.clues().every((clue) => this.pairedClues().has(clue))
  );

  ngOnInit(): void {
    // Inputs are set before ngOnInit; the player recreates this component
    // per exercise, so one-time tile construction from inputs is correct.
    this.tiles.set(shuffled(this.pronouns()));
  }

  /** The pronoun this clue is paired with, or null. */
  pairedWith(clue: string): string | null {
    return this.pairings().find((p) => p.clue === clue)?.pronoun ?? null;
  }

  /** Tap a clue: select it, or release an already-paired clue. */
  tapClue(clue: string): void {
    if (this.locked()) {
      return;
    }
    const paired = this.pairedWith(clue);
    if (paired !== null) {
      this.pairings.update((list) => list.filter((p) => p.clue !== clue));
      this.selectedClue.set(null);
      this.announce(`${clue} pairing released.`);
      return;
    }
    if (this.selectedClue() === clue) {
      this.selectedClue.set(null);
      this.announce('Selection cleared.');
      return;
    }
    this.selectedClue.set(clue);
    this.announce(`${clue} selected. Now choose its pronoun.`);
  }

  /** Tap a pronoun tile: pair it with the selected clue. */
  tapPronoun(pronoun: string): void {
    if (this.locked()) {
      return;
    }
    const clue = this.selectedClue();
    if (clue === null) {
      this.announce('Choose a clue first, then tap its pronoun.');
      return;
    }
    const previous = this.pairings().find((p) => p.pronoun === pronoun);
    this.pairings.update((list) => [
      ...list.filter((p) => p.clue !== clue && p.pronoun !== pronoun),
      { clue, pronoun },
    ]);
    this.selectedClue.set(null);
    this.announce(
      previous === undefined
        ? `${clue} paired with ${pronoun}.`
        : `${previous.clue} released; ${clue} paired with ${pronoun}.`
    );
  }

  /** Reset control: release every pairing. */
  resetBoard(): void {
    if (this.locked()) {
      return;
    }
    this.pairings.set([]);
    this.selectedClue.set(null);
    this.announce('Board reset.');
  }

  /** Check control: emit the complete pairing for server-side grading. */
  check(): void {
    if (!this.isComplete() || this.locked()) {
      return;
    }
    const byClue = new Map(this.pairings().map((p) => [p.clue, p.pronoun]));
    this.submit.emit({
      pairs: this.clues().map((clue) => ({ clue, pronoun: byClue.get(clue) ?? '' })),
    });
  }

  private announce(message: string): void {
    this.announcement.set(message);
  }
}
