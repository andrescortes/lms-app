import { TestBed } from '@angular/core/testing';
import confetti from 'canvas-confetti';
import { LessonSummaryComponent } from './lesson-summary.component';

vi.mock('canvas-confetti', () => ({ default: vi.fn() }));

type Fixture = ReturnType<typeof TestBed.createComponent<LessonSummaryComponent>>;

const mockedConfetti = vi.mocked(confetti);

/**
 * T024: `canvas-confetti` fires once on entry (mocked module — it needs a
 * real canvas) and is skipped under `prefers-reduced-motion`, accuracy
 * percentage, XP earned, best streak, continue-to-next-lesson button
 * (FR-019).
 */
describe('LessonSummaryComponent', () => {
  const originalMatchMedia = window.matchMedia;

  function stubMatchMedia(matches: boolean): void {
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      writable: true,
      value: vi.fn((query: string) => ({
        matches,
        media: query,
        onchange: null,
        addListener: vi.fn(),
        removeListener: vi.fn(),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
        dispatchEvent: vi.fn(() => true),
      })),
    });
  }

  function setup(): Fixture {
    const fixture = TestBed.createComponent(LessonSummaryComponent);
    fixture.componentRef.setInput('accuracyPercent', 83);
    fixture.componentRef.setInput('xpEarned', 110);
    fixture.componentRef.setInput('bestStreak', 4);
    fixture.detectChanges();
    return fixture;
  }

  beforeEach(() => {
    mockedConfetti.mockClear();
    stubMatchMedia(false);
    TestBed.configureTestingModule({ imports: [LessonSummaryComponent] });
  });

  afterEach(() => {
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      writable: true,
      value: originalMatchMedia,
    });
  });

  it('fires canvas-confetti exactly once on entry', () => {
    setup();
    expect(mockedConfetti).toHaveBeenCalledTimes(1);
    expect(mockedConfetti.mock.calls[0][0]).toMatchObject({ particleCount: 120 });
  });

  it('never fires twice for one mount', () => {
    const fixture = setup();
    fixture.detectChanges();
    fixture.detectChanges();
    expect(mockedConfetti).toHaveBeenCalledTimes(1);
  });

  it('skips the celebration under prefers-reduced-motion', () => {
    stubMatchMedia(true);
    setup();
    expect(mockedConfetti).not.toHaveBeenCalled();
  });

  it('shows accuracy percentage, XP earned and best streak', () => {
    const fixture = setup();
    const stats = fixture.nativeElement.querySelectorAll('.stat dd');

    expect(stats[0].textContent?.trim()).toBe('83%');
    expect(stats[1].textContent?.trim()).toBe('110');
    expect(stats[2].textContent?.trim()).toBe('4');
    const labels = fixture.nativeElement.querySelectorAll('.stat dt');
    expect(labels[0].textContent?.trim()).toBe('Accuracy');
    expect(labels[1].textContent?.trim()).toBe('XP earned');
    expect(labels[2].textContent?.trim()).toBe('Best streak');
  });

  it('continue-to-next-lesson button emits', () => {
    const nexts: number[] = [];
    const fixture = setup();
    fixture.componentInstance.continueToNext.subscribe(() => nexts.push(1));

    const button = (fixture.nativeElement as HTMLElement).querySelector<HTMLButtonElement>(
      '.next-btn'
    );
    expect(button?.textContent).toContain('Continue to next lesson');
    button?.click();

    expect(nexts).toHaveLength(1);
  });
});
