import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';
import { Subject, of, throwError } from 'rxjs';
import { Unit, UnitLesson } from '../../core/models/learning.model';
import { LearningApiService } from '../../core/services/learning-api.service';
import { LearningCatalogComponent } from './learning-catalog.component';

type Fixture = ComponentFixture<LearningCatalogComponent>;

/** Seeded Unit 1 shape (`a1-u1`) with Lesson 1 progress overridable. */
function makeUnits(l1Progress: Partial<UnitLesson> = {}): Unit[] {
  return [
    {
      id: 'a1-u1',
      cefrLevel: 'A1',
      orderIndex: 1,
      title: 'Subject Pronouns',
      description: 'Meet the English subject pronouns.',
      lessons: [
        {
          id: 'a1-u1-l1',
          orderIndex: 1,
          title: 'Singular Pronouns (I, You, He, She, It)',
          xpReward: 50,
          completed: false,
          score: null,
          ...l1Progress,
        },
        {
          id: 'a1-u1-l2',
          orderIndex: 2,
          title: 'Plural Pronouns & Review (We, You, They)',
          xpReward: 75,
          completed: false,
          score: null,
        },
      ],
    },
  ];
}

/**
 * T036: Unit 1 "Subject Pronouns" lists both lessons in order, per-lesson
 * completion status and score render from the server response, status
 * survives a re-fetch (reload) with no client-side state, and "Start
 * lesson" navigates to the player route (FR-004 UI, SC-003).
 */
describe('LearningCatalogComponent', () => {
  let api: { getUnits: ReturnType<typeof vi.fn> };
  let navigate: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    api = { getUnits: vi.fn() };
    navigate = vi.fn();
    TestBed.configureTestingModule({
      imports: [LearningCatalogComponent],
      providers: [
        { provide: LearningApiService, useValue: api },
        { provide: Router, useValue: { navigate } },
      ],
    });
  });

  /** Creates the component and flushes the initial `getUnits` fetch. */
  async function mount(): Promise<Fixture> {
    const fixture = TestBed.createComponent(LearningCatalogComponent);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    return fixture;
  }

  /** Typed DOM root (`ComponentFixture.nativeElement` is untyped). */
  function root(fixture: Fixture): HTMLElement {
    return fixture.nativeElement as HTMLElement;
  }

  function text(fixture: Fixture, selector: string): string {
    const element = root(fixture).querySelector(selector);
    if (element === null) {
      throw new Error(`${selector} not found`);
    }
    return element.textContent?.trim() ?? '';
  }

  function lessonTitles(fixture: Fixture): string[] {
    return Array.from(
      root(fixture).querySelectorAll('.lesson-title'),
      (element) => element.textContent?.trim() ?? ''
    );
  }

  function statuses(fixture: Fixture): string[] {
    return Array.from(
      root(fixture).querySelectorAll('.lesson-status'),
      (element) => element.textContent?.trim() ?? ''
    );
  }

  function scoreText(fixture: Fixture): string | null {
    const element = root(fixture).querySelector('.lesson-score');
    return element === null ? null : element.textContent?.trim() ?? '';
  }

  it('lists Unit 1 "Subject Pronouns" with both lessons in order', async () => {
    api.getUnits.mockReturnValue(of(makeUnits()));
    const fixture = await mount();

    expect(text(fixture, '.unit-title')).toBe('Subject Pronouns');
    expect(lessonTitles(fixture)).toEqual([
      'Singular Pronouns (I, You, He, She, It)',
      'Plural Pronouns & Review (We, You, They)',
    ]);
  });

  it('requests the A1 catalog from the server', async () => {
    api.getUnits.mockReturnValue(of(makeUnits()));
    await mount();

    expect(api.getUnits).toHaveBeenCalledWith('A1');
  });

  it('renders completion status and score from the server response', async () => {
    api.getUnits.mockReturnValue(of(makeUnits({ completed: true, score: 60 })));
    const fixture = await mount();

    expect(statuses(fixture)).toEqual(['Completed', 'Not started']);
    expect(scoreText(fixture)).toBe('Score: 60');
  });

  it('shows in-progress status when a score exists but the lesson is unfinished', async () => {
    api.getUnits.mockReturnValue(of(makeUnits({ score: 40 })));
    const fixture = await mount();

    expect(statuses(fixture)).toEqual(['In progress', 'Not started']);
    expect(scoreText(fixture)).toBe('Score: 40');
  });

  it('survives a reload: a fresh mount re-fetches and renders the persisted status with no client-side state', async () => {
    // Earlier session: Lesson 1 not completed yet.
    api.getUnits.mockReturnValue(of(makeUnits()));
    const first = await mount();
    expect(statuses(first)).toEqual(['Not started', 'Not started']);
    expect(scoreText(first)).toBeNull();

    // Reload: the server now reports Lesson 1 as completed with its score.
    api.getUnits.mockReturnValue(of(makeUnits({ completed: true, score: 60 })));
    const reloaded = await mount();

    expect(api.getUnits).toHaveBeenCalledTimes(2);
    expect(statuses(reloaded)).toEqual(['Completed', 'Not started']);
    expect(scoreText(reloaded)).toBe('Score: 60');
  });

  it('navigates to the player route when Start lesson is clicked', async () => {
    api.getUnits.mockReturnValue(of(makeUnits()));
    const fixture = await mount();

    const buttons = Array.from(
      root(fixture).querySelectorAll<HTMLButtonElement>('.start-btn')
    );
    buttons[1].click();
    fixture.detectChanges();

    expect(navigate).toHaveBeenCalledWith(['/learning', 'a1-u1-l2']);
  });

  it('shows a loading state while the request is in flight', async () => {
    const pending = new Subject<Unit[]>();
    api.getUnits.mockReturnValue(pending.asObservable());
    const fixture = TestBed.createComponent(LearningCatalogComponent);
    fixture.detectChanges();

    expect(text(fixture, '[role="status"]')).toContain('Loading');

    pending.next(makeUnits());
    await fixture.whenStable();
    fixture.detectChanges();

    expect(root(fixture).querySelector('[role="status"]')).toBeNull();
    expect(lessonTitles(fixture)).toHaveLength(2);
  });

  it('shows an error with a retry control when the request fails, and retry re-fetches', async () => {
    api.getUnits
      .mockReturnValueOnce(throwError(() => new Error('boom')))
      .mockReturnValue(of(makeUnits({ completed: true, score: 60 })));
    const fixture = await mount();

    expect(root(fixture).querySelector('[role="alert"]')).not.toBeNull();
    expect(text(fixture, '.error-text')).toContain('Could not load');

    root(fixture).querySelector<HTMLButtonElement>('.retry-btn')?.click();
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(api.getUnits).toHaveBeenCalledTimes(2);
    expect(root(fixture).querySelector('[role="alert"]')).toBeNull();
    expect(lessonTitles(fixture)).toHaveLength(2);
  });
});
