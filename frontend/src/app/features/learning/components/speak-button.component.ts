import { Component, inject, input } from '@angular/core';
import { SLOW_SPEECH_RATE, SpeechService } from '../../../core/services/speech.service';
import { LucideIconComponent } from './lucide-icon.component';

/**
 * Speaker control for any lesson text (pronunciation, FR-013/FR-014).
 *
 * - Normal button plays the text with the `SpeechService` en-US voice.
 * - Slow button plays the same text at the pinned 0.8x rate.
 * - When the browser has no usable `speechSynthesis`, the whole control is
 *   hidden and nothing breaks (US4 scenario 3).
 */
@Component({
  selector: 'app-speak-button',
  imports: [LucideIconComponent],
  template: `
    @if (speech.supported()) {
      <div class="speak-controls inline-flex items-center gap-1" role="group" aria-label="Pronunciation controls">
        <button
          type="button"
          class="speak-btn inline-flex min-h-9 min-w-9 cursor-pointer items-center justify-center gap-0.5 rounded-full border border-slate-400 bg-white px-2 py-1 text-slate-900 hover:bg-slate-200 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
          (click)="play(false)"
          [attr.aria-label]="'Play pronunciation of ' + text()"
          title="Play pronunciation"
        >
          <app-lucide-icon name="speaker" [size]="18"></app-lucide-icon>
        </button>
        <button
          type="button"
          class="speak-btn speak-slow inline-flex min-h-9 min-w-9 cursor-pointer items-center justify-center gap-0.5 rounded-full border border-slate-400 bg-white px-2 py-1 text-slate-900 hover:bg-slate-200 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
          (click)="play(true)"
          [attr.aria-label]="'Play pronunciation of ' + text() + ' at slow speed'"
          [title]="'Play at ' + slowRate + 'x speed'"
        >
          <app-lucide-icon name="speaker" [size]="14"></app-lucide-icon>
          <span class="slow-label text-[0.6875rem] font-semibold leading-none">{{ slowRate }}x</span>
        </button>
      </div>
    }
  `,
})
export class SpeakButtonComponent {
  private readonly speech = inject(SpeechService);

  /** The word or sentence this control pronounces. */
  readonly text = input.required<string>();

  /** Pinned slower playback rate (0.8), surfaced in the UI. */
  protected readonly slowRate = SLOW_SPEECH_RATE;

  protected play(slow: boolean): void {
    this.speech.speak(this.text(), slow);
  }
}