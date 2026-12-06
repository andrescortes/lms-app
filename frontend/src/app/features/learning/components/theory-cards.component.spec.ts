import { TestBed } from '@angular/core/testing';
import { TheoryCard } from '../../../core/models/learning.model';
import { TheoryCardsComponent } from './theory-cards.component';

type Fixture = ReturnType<typeof TestBed.createComponent<TheoryCardsComponent>>;

/** Lesson 1 theory cards as seeded (FR-003). */
const CARDS: TheoryCard[] = [
  { pronoun: 'I', spanish: 'Yo', rule: "Use 'I' to talk about yourself.", example: 'I am a student.' },
  { pronoun: 'You', spanish: 'Tú', rule: "Use 'you' for the person you are talking to.", example: 'You are my friend.' },
  { pronoun: 'He', spanish: 'Él', rule: "Use 'he' for one male person.", example: 'He is my brother.' },
  { pronoun: 'She', spanish: 'Ella', rule: "Use 'she' for one female person.", example: 'She is my sister.' },
  { pronoun: 'It', spanish: 'Ello', rule: "Use 'it' for animals and things.", example: 'It is a dog.' },
];

/**
 * T022: one card per pronoun with Spanish meaning (togglable), usage rule,
 * example sentence, audio control; practice locked until theory is started
 * (FR-014).
 *
 * jsdom has no speechSynthesis, so the audio tests stub a minimal fake (and
 * a SpeechSynthesisUtterance constructor) to keep `SpeechService.supported`
 * true and observe what would be spoken. The app is zoneless, so every
 * interaction is followed by `detectChanges()`.
 */
describe('TheoryCardsComponent', () => {
  interface FakeUtterance {
    text: string;
    lang: string;
    rate: number;
  }

  let speakMock: ReturnType<typeof vi.fn>;
  let cancelMock: ReturnType<typeof vi.fn>;

  function setup(): Fixture {
    const fixture = TestBed.createComponent(TheoryCardsComponent);
    fixture.componentRef.setInput('cards', CARDS);
    fixture.detectChanges();
    return fixture;
  }

  function cards(element: HTMLElement): HTMLElement[] {
    return Array.from(element.querySelectorAll<HTMLElement>('.flashcard'));
  }

  function studyAll(fixture: Fixture): void {
    const element = fixture.nativeElement as HTMLElement;
    for (const card of cards(element)) {
      card.querySelector<HTMLButtonElement>('.study-btn')?.click();
      fixture.detectChanges();
    }
  }

  beforeEach(() => {
    speakMock = vi.fn();
    cancelMock = vi.fn();
    Object.defineProperty(window, 'speechSynthesis', {
      configurable: true,
      value: { speak: speakMock, cancel: cancelMock, getVoices: () => [] },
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
    TestBed.configureTestingModule({ imports: [TheoryCardsComponent] });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    Reflect.deleteProperty(window, 'speechSynthesis');
  });

  it('renders one flashcard per pronoun with badge and example', () => {
    const fixture = setup();
    const element = fixture.nativeElement as HTMLElement;

    const rendered = cards(element);
    expect(rendered).toHaveLength(CARDS.length);
    for (const card of CARDS) {
      const badge = rendered.find((el) => el.querySelector('.badge')?.textContent?.trim() === card.pronoun);
      expect(badge).toBeTruthy();
      expect(badge?.querySelector('.example')?.textContent?.trim()).toBe(card.example);
    }
  });

  it('hides the rule until the card is studied, then reveals it', () => {
    const fixture = setup();
    const element = fixture.nativeElement as HTMLElement;

    expect(element.querySelector('.rule')).toBeNull();
    expect(cards(element).every((card) => card.querySelector('.study-btn'))).toBe(true);

    cards(element)[3].querySelector<HTMLButtonElement>('.study-btn')?.click();
    fixture.detectChanges();

    expect(cards(element)[3].querySelector('.rule')?.textContent).toBe(CARDS[3].rule);
  });

  it('toggles the Spanish meaning of a studied card', () => {
    const fixture = setup();
    const element = fixture.nativeElement as HTMLElement;

    studyAll(fixture);
    const card = cards(element)[3];
    expect(card.querySelector('.spanish')).toBeNull();

    const toggle = card.querySelector<HTMLButtonElement>('.toggle-btn');
    expect(toggle?.textContent).toContain('Show Spanish');
    toggle?.click();
    fixture.detectChanges();
    expect(card.querySelector('.spanish')?.textContent).toContain(CARDS[3].spanish);
    expect(toggle?.getAttribute('aria-expanded')).toBe('true');

    toggle?.click();
    fixture.detectChanges();
    expect(card.querySelector('.spanish')).toBeNull();
    expect(toggle?.textContent).toContain('Show Spanish');
  });

  it('offers an audio control that speaks the example sentence', () => {
    const fixture = setup();
    const element = fixture.nativeElement as HTMLElement;
    const card = cards(element)[2]; // "He is my brother."

    const buttons = Array.from(card.querySelectorAll<HTMLButtonElement>('app-speak-button button'));
    expect(buttons.length).toBeGreaterThan(0);

    buttons[0].click();
    expect(speakMock).toHaveBeenCalledTimes(1);
    const spoken = speakMock.mock.calls[0][0] as FakeUtterance;
    expect(spoken.text).toBe(CARDS[2].example);
    expect(spoken.lang).toBe('en-US');
    expect(spoken.rate).toBe(1);

    // The slow control uses the pinned 0.8x rate (FR-013).
    buttons[1].click();
    const slow = speakMock.mock.calls[1][0] as FakeUtterance;
    expect(slow.rate).toBe(0.8);
  });

  it('keeps practice locked until every card is studied (FR-014 gate)', () => {
    const starts: number[] = [];
    const fixture = setup();
    fixture.componentInstance.startPractice.subscribe(() => starts.push(1));
    const element = fixture.nativeElement as HTMLElement;
    const start = element.querySelector<HTMLButtonElement>('.start-btn');

    expect(start?.disabled).toBe(true);
    expect(element.querySelector('.progress-text')?.textContent).toContain('0 of 5');

    // Studying only some cards keeps the gate closed.
    cards(element)[0].querySelector<HTMLButtonElement>('.study-btn')?.click();
    fixture.detectChanges();
    expect(start?.disabled).toBe(true);
    expect(element.querySelector('.progress-text')?.textContent).toContain('1 of 5');
    start?.click();
    expect(starts).toHaveLength(0);

    studyAll(fixture);
    expect(start?.disabled).toBe(false);
    expect(element.querySelector('.progress-text')?.textContent).toContain('5 of 5');

    start?.click();
    expect(starts).toHaveLength(1);
  });
});
