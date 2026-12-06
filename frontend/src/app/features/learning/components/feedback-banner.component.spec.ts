import { TestBed } from '@angular/core/testing';
import { SubmitResult } from '../../../core/models/learning.model';
import { FeedbackBannerComponent } from './feedback-banner.component';

type Fixture = ReturnType<typeof TestBed.createComponent<FeedbackBannerComponent>>;

function result(overrides: Partial<SubmitResult> = {}): SubmitResult {
  return {
    correct: true,
    explanation: "'She' replaces one female person, so Maria becomes 'She'.",
    correctAnswer: ['She', 'is', 'my', 'sister'],
    pointsEarned: 10,
    ...overrides,
  };
}

/**
 * T023: green when correct, amber when incorrect, server explanation always
 * shown, correct answer revealed when wrong, pronunciation button, Continue
 * button, ARIA live-region announcement and focus move to Continue
 * (FR-018, FR-021, SC-002).
 *
 * jsdom has no speechSynthesis, so the pronunciation test stubs a minimal
 * fake (plus a SpeechSynthesisUtterance constructor) to keep
 * `SpeechService.supported` true and observe what would be spoken.
 */
describe('FeedbackBannerComponent', () => {
  let speakMock: ReturnType<typeof vi.fn>;

  function setup(value: SubmitResult): Fixture {
    const fixture = TestBed.createComponent(FeedbackBannerComponent);
    fixture.componentRef.setInput('result', value);
    fixture.detectChanges();
    return fixture;
  }

  function continueButton(element: HTMLElement): HTMLButtonElement {
    const button = element.querySelector<HTMLButtonElement>('.continue-btn');
    if (!button) {
      throw new Error('continue button not found');
    }
    return button;
  }

  beforeEach(() => {
    speakMock = vi.fn();
    Object.defineProperty(window, 'speechSynthesis', {
      configurable: true,
      value: { speak: speakMock, cancel: vi.fn(), getVoices: () => [] },
    });
    vi.stubGlobal(
      'SpeechSynthesisUtterance',
      class {
        text: string;
        lang = '';
        rate = 1;
        voice: SpeechSynthesisVoice | null = null;
        constructor(text: string) {
          this.text = text;
        }
      }
    );
    TestBed.configureTestingModule({ imports: [FeedbackBannerComponent] });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    Reflect.deleteProperty(window, 'speechSynthesis');
  });

  it('shows the green correct state with the verdict and XP chip', () => {
    const fixture = setup(result());
    const element = fixture.nativeElement as HTMLElement;

    expect(element.querySelector('.feedback-banner')?.classList.contains('feedback-banner--correct')).toBe(true);
    expect(element.querySelector('.feedback-banner')?.classList.contains('feedback-banner--incorrect')).toBe(false);
    expect(element.querySelector('.verdict')?.textContent).toContain('Correct!');
    expect(element.querySelector('.xp-chip')?.textContent).toContain('+10 XP');
  });

  it('shows the amber incorrect state', () => {
    const fixture = setup(result({ correct: false, pointsEarned: 0 }));
    const element = fixture.nativeElement as HTMLElement;

    expect(element.querySelector('.feedback-banner')?.classList.contains('feedback-banner--incorrect')).toBe(true);
    expect(element.querySelector('.verdict')?.textContent).toContain('Not quite');
    expect(element.querySelector('.xp-chip')).toBeNull();
  });

  it('always shows the server explanation (SC-002)', () => {
    const correct = setup(result());
    const incorrect = setup(result({ correct: false, pointsEarned: 0 }));

    for (const fixture of [correct, incorrect]) {
      const explanation = fixture.nativeElement.querySelector('.explanation');
      expect(explanation?.textContent).toBe(result().explanation);
    }
  });

  it('reveals the correct answer only when the answer was wrong', () => {
    const wrong = setup(result({ correct: false, pointsEarned: 0 }));
    const wrongAnswer = wrong.nativeElement.querySelector('.correct-answer');
    expect(wrongAnswer?.textContent).toContain('Correct answer:');
    expect(wrongAnswer?.textContent).toContain('She is my sister');

    const right = setup(result());
    expect(right.nativeElement.querySelector('.correct-answer')).toBeNull();
  });

  it('formats pair-shaped correct answers (matching puzzles)', () => {
    const fixture = setup(
      result({
        correct: false,
        pointsEarned: 0,
        correctAnswer: [
          { clue: 'Maria', pronoun: 'She' },
          { clue: 'The dog', pronoun: 'It' },
        ],
      })
    );
    const answer = fixture.nativeElement.querySelector('.correct-answer');
    expect(answer?.textContent).toContain('Maria → She');
    expect(answer?.textContent).toContain('The dog → It');
  });

  it('offers a pronunciation button that speaks the answer', () => {
    const fixture = setup(result());
    const element = fixture.nativeElement as HTMLElement;
    const speakButton = element.querySelector<HTMLButtonElement>('app-speak-button button');

    expect(speakButton).toBeTruthy();
    speakButton?.click();
    expect(speakMock).toHaveBeenCalledTimes(1);
    expect((speakMock.mock.calls[0][0] as { text: string }).text).toBe('She is my sister');
  });

  it('announces through the ARIA live region', () => {
    const fixture = setup(result({ correct: false, pointsEarned: 0 }));
    const banner = fixture.nativeElement.querySelector('[role="status"]');

    expect(banner).toBeTruthy();
    expect(banner?.getAttribute('aria-live')).toBe('polite');
    expect(banner?.textContent).toContain(result().explanation);
  });

  it('moves focus to the Continue button when the banner appears', () => {
    const fixture = setup(result());
    const element = fixture.nativeElement as HTMLElement;

    expect(document.activeElement).toBe(continueButton(element));
  });

  it('Continue emits proceed', () => {
    const proceeds: number[] = [];
    const fixture = setup(result());
    fixture.componentInstance.proceed.subscribe(() => proceeds.push(1));

    continueButton(fixture.nativeElement).click();

    expect(proceeds).toHaveLength(1);
  });
});
