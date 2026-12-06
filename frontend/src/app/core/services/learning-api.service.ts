import { HttpClient, HttpParams } from '@angular/common/http';
import { Service, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { CEFRCode } from '../models/auth.model';
import {
  LessonDetail,
  ProgressSummary,
  SubmitResult,
  Unit,
} from '../models/learning.model';

/**
 * Typed client for the learning API (`/api/learning/*`), served by lms-core
 * through the authenticated gateway proxy. Follows the `LmsApiService`
 * pattern: inject(HttpClient), a private base URL, and typed Observables.
 */
@Service()
export class LearningApiService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = '/api/learning';

  /**
   * Units with their lessons in order and the student's completion status
   * per lesson. When `level` is omitted the server defaults to the
   * trusted user's CEFR level.
   */
  getUnits(level?: CEFRCode): Observable<Unit[]> {
    const params = level === undefined ? undefined : new HttpParams().set('level', level);
    return this.http.get<Unit[]>(`${this.baseUrl}/units`, { params });
  }

  /**
   * Lesson theory cards and exercises in seeded order, with answer keys
   * and grading data stripped server-side.
   */
  getLesson(lessonId: string): Observable<LessonDetail> {
    return this.http.get<LessonDetail>(`${this.baseUrl}/lessons/${encodeURIComponent(lessonId)}`);
  }

  /**
   * Submits one answer for grading. The request envelope is the pinned
   * `{ "answer": <per-type payload> }` object; the server validates the
   * per-type shape and returns the graded result (one submission per
   * exercise; duplicates are rejected with 409).
   */
  submitAttempt(exerciseId: string, answer: unknown): Observable<SubmitResult> {
    return this.http.post<SubmitResult>(
      `${this.baseUrl}/exercises/${encodeURIComponent(exerciseId)}/submit`,
      { answer },
    );
  }

  /**
   * Marks a lesson complete and returns the updated progress summary.
   * Idempotent: re-completing returns the current summary without
   * re-awarding XP.
   */
  completeLesson(lessonId: string): Observable<ProgressSummary> {
    return this.http.post<ProgressSummary>(
      `${this.baseUrl}/lessons/${encodeURIComponent(lessonId)}/complete`,
      {},
    );
  }
}