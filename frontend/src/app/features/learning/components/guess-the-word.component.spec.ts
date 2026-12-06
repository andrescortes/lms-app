import { TestBed } from '@angular/core/testing';
import { GuessTheWordComponent, HintLevel } from './guess-the-word.component';

type Fixture = ReturnType<typeof TestBed.createComponent<GuessTheWordComponent>>;

/**
 * T021: on-screen letter tiles fill slots, Hint reveals first letter then the
 * grammar tip and stops when exhausted, physical keyboard input works
 * (FR-017, FR-020, FR-021).
 *
 * The server strips the answer word from the payload (FR-005), so slots are
 * generated from typed letters and grading stays server-side. The app is
 * zoneless, so every interaction is followed by `detectChanges()`.
 */
describe('GuessTheWordComponent', () => {
  const CLUE = '___ is my brother (Carlos)';
  const HINT_FIRST = 'H';
  const HINT_TIP = 'Used for a male.';

  function setup(locked = false): { fixture: Fixture; submits: string[]; hints: HintLevel[] } {
    const fixture = TestBed.createComponent(GuessTheWordComponent);
    fixture.componentRef.setInput('clue', CLUE);
    fixture.componentRef.setInput('hintFirst', HINT_FIRST);
    fixture.componentRef.setInput('hintTip', HINT_TIP);
    fixture.componentRef.setInput('locked', locked);
    const submits: string[] = [];
    const hints: HintLevel[] = [];
    fixture.componentInstance.submit.subscribe((word) => submits.push(word));
    fixture.componentInstance.hintUsed.subscribe((level) => hints.push(level));
    fixture.detectChanges();
    return { fixture, submits, hints };
  }

  function keyButtons(element: HTMLElement): HTMLButtonElement[] {
    return Array.from(element.querySelectorAll<HTMLButtonElement>('.letter-keys .key'));
  }

  function letterKey(element: HTMLElement, letter: string): HTMLButtonElement {
    const key = keyButtons(element).find((b) => b.textContent?.trim() === letter);
    if (!key) {
      throw new Error(`letter key "${letter}" not found`);
    }
    return key;
  }

  function filledSlots(element: HTMLElement): HTMLElement[] {
    return Array.from(element.querySelectorAll<HTMLElement>('.letter-slot--filled'));
  }

  function slotText(element: HTMLElement): string {
    return filledSlots(element)
      .map((slot) => slot.textContent?.trim())
      .join('');
  }

  function typeKeydown(host: HTMLElement, key: string): void {
    host.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
  }

  beforeEach(() => {
    TestBed.configureTestingModule({ imports: [GuessTheWordComponent] });
  });

  it('renders the clue, an A–Z tile keyboard and the utility keys', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.querySelector('.clue')?.textContent?.trim()).toBe(CLUE);
    expect(element.querySelectorAll('.letter-keys .key:not(.key--util)')).toHaveLength(26);
    expect(element.querySelector('[aria-label="Delete last letter"]')).toBeTruthy();
    // Only the empty cursor slot before any input.
    expect(filledSlots(element)).toHaveLength(0);
    expect(element.querySelector('.letter-slot--cursor')).toBeTruthy();
  });

  it('on-screen letter tiles fill the slots', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    letterKey(element, 'H').click();
    fixture.detectChanges();
    letterKey(element, 'E').click();
    fixture.detectChanges();

    expect(slotText(element)).toBe('HE');
    expect(filledSlots(element)).toHaveLength(2);
  });

  it('supports physical keyboard input and Backspace', () => {
    const { fixture } = setup();
    const host = fixture.nativeElement as HTMLElement;

    typeKeydown(host, 's');
    typeKeydown(host, 'h');
    typeKeydown(host, 'e');
    fixture.detectChanges();
    expect(slotText(host)).toBe('SHE');

    typeKeydown(host, 'Backspace');
    fixture.detectChanges();
    expect(slotText(host)).toBe('SH');

    // Non-letter keys are ignored.
    typeKeydown(host, 'Shift');
    fixture.detectChanges();
    expect(slotText(host)).toBe('SH');
  });

  it('backspace and clear controls empty the slots', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    letterKey(element, 'H').click();
    letterKey(element, 'E').click();
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('[aria-label="Delete last letter"]')?.click();
    fixture.detectChanges();
    expect(slotText(element)).toBe('H');

    Array.from(element.querySelectorAll<HTMLButtonElement>('.key--util'))
      .find((b) => b.textContent?.trim() === 'Clear')
      ?.click();
    fixture.detectChanges();
    expect(filledSlots(element)).toHaveLength(0);
  });

  it('Hint reveals the first letter, then the grammar tip, then stops', () => {
    const { fixture, hints } = setup();
    const element = fixture.nativeElement as HTMLElement;
    const hintButton = element.querySelector<HTMLButtonElement>('.hint-btn');

    hintButton?.click();
    fixture.detectChanges();
    expect(element.querySelector('.hint-line--letter')?.textContent).toContain(HINT_FIRST);
    expect(element.querySelector('.hint-line--tip')).toBeNull();
    expect(hints).toEqual([1]);
    expect(element.querySelector('[role="status"]')?.textContent).toContain('starts with H');

    hintButton?.click();
    fixture.detectChanges();
    expect(element.querySelector('.hint-line--tip')?.textContent).toContain(HINT_TIP);
    expect(hints).toEqual([1, 2]);

    // Exhausted: disabled, relabelled, and further clicks change nothing.
    expect(hintButton?.disabled).toBe(true);
    expect(hintButton?.textContent).toContain('No hints left');
    hintButton?.click();
    fixture.detectChanges();
    expect(hints).toEqual([1, 2]);
  });

  it('Check emits the typed word and stays disabled while empty', () => {
    const { fixture, submits } = setup();
    const element = fixture.nativeElement as HTMLElement;
    const check = element.querySelector<HTMLButtonElement>('.check-btn');

    expect(check?.disabled).toBe(true);
    check?.click();
    expect(submits).toHaveLength(0);

    letterKey(element, 'H').click();
    letterKey(element, 'E').click();
    fixture.detectChanges();
    expect(check?.disabled).toBe(false);
    check?.click();

    expect(submits).toEqual(['HE']);
  });

  it('announces hint reveals through the ARIA live region', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;
    const live = element.querySelector('[role="status"]');

    expect(live?.textContent?.trim()).toBe('');
    element.querySelector<HTMLButtonElement>('.hint-btn')?.click();
    fixture.detectChanges();
    expect(live?.textContent).toContain('Hint');
  });

  it('freezes the board while locked (submission in flight)', () => {
    const { fixture, submits } = setup(true);
    const host = fixture.nativeElement as HTMLElement;
    const element = host;

    expect(keyButtons(element).every((key) => key.disabled)).toBe(true);
    letterKey(element, 'H').click();
    fixture.detectChanges();
    typeKeydown(host, 'E');
    fixture.detectChanges();
    expect(filledSlots(element)).toHaveLength(0);

    element.querySelector<HTMLButtonElement>('.hint-btn')?.click();
    fixture.detectChanges();
    expect(element.querySelector('.hint-line--letter')).toBeNull();

    expect(element.querySelector<HTMLButtonElement>('.check-btn')?.disabled).toBe(true);
    expect(submits).toHaveLength(0);
  });
});
