import { Component, input, output } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import confetti from 'canvas-confetti';
import { LucideIconComponent } from './lucide-icon.component';

/**
 * Stage C celebration screen (FR-019): fires `canvas-confetti` exactly once
 * on entry — skipped entirely under `prefers-reduced-motion: reduce` — and
 * shows accuracy percentage, XP earned and best streak with a
 * continue-to-next-lesson button.
 */
@Component({
  selector: 'app-lesson-summary',
  imports: [LucideIconComponent, MatButtonModule],
  templateUrl: './lesson-summary.component.html',
  styleUrl: './lesson-summary.component.scss',
})
export class LessonSummaryComponent {
  /** Share of exercises answered correctly (0–100). */
  readonly accuracyPercent = input.required<number>();

  /** Total XP earned for the run, including the lesson reward. */
  readonly xpEarned = input.required<number>();

  /** Longest run of consecutive correct answers. */
  readonly bestStreak = input.required<number>();

  /** Emitted by the continue-to-next-lesson button. */
  readonly continueToNext = output<void>();

  /** Guard so the celebration can never fire twice for one mount. */
  private celebrated = false;

  ngAfterViewInit(): void {
    if (this.celebrated) {
      return;
    }
    this.celebrated = true;
    if (this.prefersReducedMotion()) {
      return;
    }
    confetti({ particleCount: 120, spread: 70, origin: { y: 0.6 } });
  }

  /** True when the host asks for reduced motion; false when unsupported. */
  private prefersReducedMotion(): boolean {
    return (
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches
    );
  }
}
