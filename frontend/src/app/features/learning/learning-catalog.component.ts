import { Component, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { Router } from '@angular/router';
import { firstValueFrom } from 'rxjs';
import { Unit, UnitLesson } from '../../core/models/learning.model';
import { LearningApiService } from '../../core/services/learning-api.service';
import { LucideIconComponent } from './components/lucide-icon.component';

/**
 * A1 learning catalog (T037, US2): Unit 1 "Subject Pronouns" with its
 * lessons, the student's persisted completion status and score per lesson,
 * and "Start lesson" navigation to the lazy player route `/learning/<id>`.
 *
 * Progress comes straight from `GET /api/learning/units?level=A1` on every
 * mount and no client-side state is kept, so completed lessons and scores
 * survive a full reload from persisted server data (SC-003).
 */
@Component({
  selector: 'app-learning-catalog',
  imports: [LucideIconComponent, MatButtonModule],
  templateUrl: './learning-catalog.component.html',
})
export class LearningCatalogComponent {
  private readonly api = inject(LearningApiService);
  private readonly router = inject(Router);

  protected readonly units = signal<Unit[]>([]);
  protected readonly isLoading = signal(false);
  protected readonly error = signal<string | null>(null);

  ngOnInit(): void {
    void this.load();
  }

  /** Fetches the A1 catalog; the server response is the only source of truth. */
  protected async load(): Promise<void> {
    if (this.isLoading()) {
      return;
    }
    this.isLoading.set(true);
    this.error.set(null);
    try {
      this.units.set(await firstValueFrom(this.api.getUnits('A1')));
    } catch {
      this.error.set(
        'Could not load your lessons. Check your connection and try again.'
      );
    } finally {
      this.isLoading.set(false);
    }
  }

  /** Retry control for load errors. */
  protected onRetry(): void {
    void this.load();
  }

  /** Heads to the lazy, sign-in-protected lesson player. */
  protected startLesson(lesson: UnitLesson): void {
    void this.router.navigate(['/learning', lesson.id]);
  }

  /** Derived from the server fields only: completed, scored, or untouched. */
  protected statusLabel(lesson: UnitLesson): string {
    if (lesson.completed) {
      return 'Completed';
    }
    return lesson.score !== null ? 'In progress' : 'Not started';
  }
}
