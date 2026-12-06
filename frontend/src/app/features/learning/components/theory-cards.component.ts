import { Component, computed, input, output, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { TheoryCard } from '../../../core/models/learning.model';
import { LucideIconComponent } from './lucide-icon.component';
import { SpeakButtonComponent } from './speak-button.component';

/** Badge colors cycled per card (FR-014 color-coded badges). */
const BADGE_COLORS: readonly string[] = ['#1d4ed8', '#16a34a', '#d97706', '#dc2626', '#7c3aed'];

/**
 * Stage A theory flashcards (FR-014): one card per pronoun with a color-coded
 * badge, the example sentence with audio playback, and a flip control that
 * reveals the usage rule plus a togglable Spanish meaning. Practice stays
 * locked until every card has been studied, then "Start practice" emits and
 * the player moves the store from theory → practice.
 */
@Component({
  selector: 'app-theory-cards',
  imports: [LucideIconComponent, SpeakButtonComponent, MatButtonModule, MatCardModule],
  templateUrl: './theory-cards.component.html',
})
export class TheoryCardsComponent {
  /** One flashcard per pronoun (lesson `theoryCards`). */
  readonly cards = input.required<TheoryCard[]>();

  /** Emitted when the theory gate is passed and practice may start. */
  readonly startPractice = output<void>();

  /** Per-card flip state (studied = rule revealed). */
  readonly studied = signal<boolean[]>([]);

  /** Per-card Spanish meaning visibility (togglable, FR-014). */
  readonly spanishShown = signal<boolean[]>([]);

  readonly studiedCount = computed(() => this.studied().filter(Boolean).length);

  readonly allStudied = computed(
    () => this.cards().length > 0 && this.studiedCount() === this.cards().length
  );

  ngOnInit(): void {
    // Inputs are set before ngOnInit; the player recreates this component
    // per lesson, so one-time initialization from inputs is correct.
    const count = this.cards().length;
    this.studied.set(Array.from({ length: count }, () => false));
    this.spanishShown.set(Array.from({ length: count }, () => false));
  }

  /** Color-coded badge color for card `index`. */
  protected badgeColor(index: number): string {
    return BADGE_COLORS[index % BADGE_COLORS.length];
  }

  /** Flip control: reveals the rule and marks the card studied. */
  studyCard(index: number): void {
    this.studied.update((list) => list.map((value, i) => (i === index ? true : value)));
  }

  /** Toggle the Spanish meaning of a studied card. */
  toggleSpanish(index: number): void {
    this.spanishShown.update((list) => list.map((value, i) => (i === index ? !value : value)));
  }

  /** Start practice — locked (no-op) until every card is studied. */
  begin(): void {
    if (!this.allStudied()) {
      return;
    }
    this.startPractice.emit();
  }
}
