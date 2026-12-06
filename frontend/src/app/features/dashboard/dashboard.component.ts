import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatToolbarModule } from '@angular/material/toolbar';
import { firstValueFrom } from 'rxjs';
import { CEFRLevel, Course, CourseDetail } from '../../core/models/lms.model';
import { LmsApiService } from '../../core/services/lms-api.service';
import { AuthStore } from '../../core/store/auth.store';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    MatToolbarModule,
    MatButtonModule,
    MatIconModule,
    MatCardModule,
    MatProgressSpinnerModule,
  ],
  styleUrl: './dashboard.component.scss',
  templateUrl: './dashboard.component.html',
})
export class DashboardComponent implements OnInit {
  protected readonly authStore = inject(AuthStore);
  private readonly lmsApi = inject(LmsApiService);

  protected readonly levels = signal<CEFRLevel[]>([]);
  protected readonly isLoadingLevels = signal(true);
  protected readonly levelsError = signal<string | null>(null);

  protected readonly courses = signal<Course[]>([]);
  protected readonly courseDetail = signal<CourseDetail | null>(null);
  protected readonly isLoadingCourses = signal(true);
  protected readonly coursesError = signal<string | null>(null);

  protected readonly pathUnits = computed(() => this.courseDetail()?.units ?? []);

  protected readonly unlockedCount = computed(
    () => this.levels().filter((lvl) => lvl.unlocked).length
  );

  protected readonly progressPercent = computed(() => {
    const total = this.levels().length;
    return total > 0 ? Math.round((this.unlockedCount() / total) * 100) : 0;
  });

  async ngOnInit(): Promise<void> {
    await Promise.all([this.loadLevels(), this.loadCourses()]);
  }

  protected async loadLevels(): Promise<void> {
    this.isLoadingLevels.set(true);
    this.levelsError.set(null);

    try {
      const response = await firstValueFrom(this.lmsApi.getLevels());
      this.levels.set(response.levels);
    } catch {
      this.levelsError.set('Unable to reach LMS Core service. Make sure backend services are running.');
    } finally {
      this.isLoadingLevels.set(false);
    }
  }

  protected async loadCourses(): Promise<void> {
    this.isLoadingCourses.set(true);
    this.coursesError.set(null);

    try {
      const response = await firstValueFrom(this.lmsApi.getCourses());
      this.courses.set(response?.courses ?? []);

      const match =
        this.courses().find((course) => course.cefr_level === this.authStore.currentLevel()) ??
        this.courses()[0];

      if (match) {
        const detail = await firstValueFrom(this.lmsApi.getCourse(match.code));
        this.courseDetail.set(detail?.course ?? null);
      }
    } catch {
      this.coursesError.set(
        'Unable to load your learning path. Make sure backend services are running.'
      );
    } finally {
      this.isLoadingCourses.set(false);
    }
  }
}
