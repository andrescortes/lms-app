import { Component, computed, input, output, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { LucideIconComponent } from './lucide-icon.component';
import { SpeakButtonComponent } from './speak-button.component';

/** On-screen letter keyboard (A–Z). */
const LETTERS: readonly string[] = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('');

/** Progressive hint levels (spec Assumptions): 0 = none, 1 = first letter,
 * 2 = grammar tip; the Hint button stops offering at 2 — never beyond the
 * seeded hint levels. */
export type HintLevel = 0 | 1 | 2;

/**
 * Letter-slot puzzle (FR-017): contextual clue, on-screen letter tiles, a
 * progressive Hint control (first letter, then the grammar tip, then
 * exhausted) and an audio cue over the clue. The typed word is emitted
 * through `submit` for server-side grading (case-insensitive word match,
 * FR-007) — the client never sees or checks the answer.
 *
 * The server strips the answer word and its length from the payload
 * (FR-005), so slots are generated from the letters typed so far, with one
 * empty cursor slot. Physical keyboard input (letters, Backspace) works via
 * a host keydown binding; every control is a button, so the game is fully
 * keyboard operable (FR-021).
 */
@Component({
  selector: 'app-guess-the-word',
  imports: [LucideIconComponent, SpeakButtonComponent, MatButtonModule],
  templateUrl: './guess-the-word.component.html',
  host: { '(keydown)': 'onKeydown($event)' },
})
export class GuessTheWordComponent {
  /** Contextual clue shown above the puzzle (payload `clue`). */
  readonly clue = input.required<string>();

  /** First letter revealed by hint 1 (payload `hintFirst`). */
  readonly hintFirst = input.required<string>();

  /** Grammar tip revealed by hint 2 (payload `hintTip`). */
  readonly hintTip = input.required<string>();

  /** True while a submission is in flight or feedback is showing. */
  readonly locked = input(false);

  /** Emits the typed word (letters joined) for server-side grading. */
  readonly submit = output<string>();

  /** Emits each newly revealed hint level (1 or 2) so the store can count. */
  readonly hintUsed = output<HintLevel>();

  protected readonly letters = LETTERS;

  /** Letters typed so far, in order. */
  readonly typed = signal<string[]>([]);

  /** Progressive hint level reached (0 = no hints yet). */
  readonly hintLevel = signal<HintLevel>(0);

  /** Live-region text for ARIA announcements (FR-021). */
  readonly announcement = signal('');

  /** First letter revealed by hint 1, or null before that. */
  readonly revealedLetter = computed(() => (this.hintLevel() >= 1 ? this.hintFirst() : null));

  /** Grammar tip revealed by hint 2, or null before that. */
  readonly revealedTip = computed(() => (this.hintLevel() >= 2 ? this.hintTip() : null));

  /** True once both hint levels are spent — the Hint button stops offering. */
  readonly hintsExhausted = computed(() => this.hintLevel() >= 2);

  readonly canSubmit = computed(() => this.typed().length > 0 && !this.locked());

  /** Progressive Hint: first letter, then grammar tip, then exhausted. */
  requestHint(): void {
    if (this.locked() || this.hintLevel() >= 2) {
      return;
    }
    const level = (this.hintLevel() + 1) as HintLevel;
    this.hintLevel.set(level);
    this.hintUsed.emit(level);
    this.announce(
      level === 1
        ? `Hint: the word starts with ${this.hintFirst()}.`
        : `Hint: ${this.hintTip()}`
    );
  }

  /** On-screen tile or physical key: append a letter. */
  addLetter(letter: string): void {
    if (this.locked()) {
      return;
    }
    this.typed.update((letters) => [...letters, letter]);
  }

  /** Remove the last typed letter (button or Backspace key). */
  backspace(): void {
    if (this.locked() || this.typed().length === 0) {
      return;
    }
    this.typed.update((letters) => letters.slice(0, -1));
    this.announce('Last letter removed.');
  }

  /** Clear control: empty every slot. */
  clearLetters(): void {
    if (this.locked() || this.typed().length === 0) {
      return;
    }
    this.typed.set([]);
    this.announce('Answer cleared.');
  }

  /** Physical keyboard input while the puzzle has focus (FR-021). */
  onKeydown(event: KeyboardEvent): void {
    if (this.locked()) {
      return;
    }
    if (/^[a-zA-Z]$/.test(event.key)) {
      event.preventDefault();
      this.addLetter(event.key.toUpperCase());
      return;
    }
    if (event.key === 'Backspace') {
      event.preventDefault();
      this.backspace();
    }
  }

  /** Check control: emit the typed word for server-side grading. */
  check(): void {
    if (!this.canSubmit()) {
      return;
    }
    this.submit.emit(this.typed().join(''));
  }

  private announce(message: string): void {
    this.announcement.set(message);
  }
}
