import {
  Component,
  ElementRef,
  Signal,
  computed,
  input,
  output,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { SubmitResult } from '../../../core/models/learning.model';
import { LucideIconComponent } from './lucide-icon.component';
import { SpeakButtonComponent } from './speak-button.component';

/**
 * Render the server's `correctAnswer` (shape varies by exercise type) as
 * readable text: string arrays join into the sentence, pair objects render
 * as "clue → pronoun". `unknown` in, `string` out — never `any` (FR-022).
 */
function formatCorrectAnswer(value: unknown): string {
  if (value === null || value === undefined) {
    return '';
  }
  if (Array.isArray(value)) {
    const parts = value.map((item) => {
      if (typeof item === 'string') {
        return item;
      }
      if (
        item !== null &&
        typeof item === 'object' &&
        'clue' in item &&
        'pronoun' in item
      ) {
        const pair = item as { clue: unknown; pronoun: unknown };
        return `${String(pair.clue)} → ${String(pair.pronoun)}`;
      }
      return JSON.stringify(item);
    });
    return value.every((item) => typeof item === 'string') ? parts.join(' ') : parts.join('; ');
  }
  if (typeof value === 'string') {
    return value;
  }
  return JSON.stringify(value);
}

/**
 * Post-submission feedback panel (FR-018): slides up (CSS animation honoring
 * `prefers-reduced-motion`) in green when the server graded the answer
 * correct, amber when incorrect. The server's explanation is always shown
 * (SC-002); when wrong, the correct answer is revealed so the student can
 * learn from the mistake (US1 scenario 5). A pronunciation button reads the
 * answer, and the content is exposed through an ARIA live region with focus
 * moved to the Continue button (FR-021, SC-005).
 */
@Component({
  selector: 'app-feedback-banner',
  imports: [LucideIconComponent, SpeakButtonComponent, MatButtonModule],
  templateUrl: './feedback-banner.component.html',
  styleUrl: './feedback-banner.component.scss',
})
export class FeedbackBannerComponent {
  /** Pinned submit response: correct, explanation, correctAnswer, pointsEarned. */
  readonly result = input.required<SubmitResult>();

  /** Emitted when the student presses Continue (next exercise or completion). */
  readonly proceed = output<void>();

  /**
   * `read: ElementRef` is required: a template ref on an element that also
   * carries a directive (here `mat-flat-button`) resolves to the directive
   * instance by default, and we need the button element for focus.
   */
  private readonly continueRef: Signal<ElementRef<HTMLButtonElement> | undefined> = viewChild('continueBtn', {
    read: ElementRef,
  });

  /** Readable correct-answer text; empty when the server sent none. */
  protected readonly answerText = computed(() => formatCorrectAnswer(this.result().correctAnswer));

  /** FR-021: focus moves to the Continue control as the banner appears. */
  ngAfterViewInit(): void {
    this.continueRef()?.nativeElement.focus();
  }
}
