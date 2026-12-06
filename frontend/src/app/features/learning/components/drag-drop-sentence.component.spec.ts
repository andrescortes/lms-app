import { TestBed } from '@angular/core/testing';
import { DragDropAnswer, DragDropSentenceComponent } from './drag-drop-sentence.component';

type Fixture = ReturnType<typeof TestBed.createComponent<DragDropSentenceComponent>>;

/**
 * T019: tap a word chip then a slot places it, tapping a placed chip returns
 * it to the bank, slot order builds the sentence, keyboard operability
 * (FR-015, FR-020, FR-021).
 *
 * jsdom cannot simulate real CDK pointer drags (no layout, no pointer
 * capture), so these tests drive the tap-to-place and keyboard paths, which
 * are the pinned touch/keyboard interaction contract. The app is zoneless,
 * so every interaction is followed by `detectChanges()` to flush the render.
 */
describe('DragDropSentenceComponent', () => {
  const WORDS = ['She', 'is', 'my', 'sister'];

  function setup(locked = false): { fixture: Fixture; submits: DragDropAnswer[] } {
    const fixture = TestBed.createComponent(DragDropSentenceComponent);
    fixture.componentRef.setInput('words', WORDS);
    fixture.componentRef.setInput('slots', 4);
    fixture.componentRef.setInput('locked', locked);
    const submits: DragDropAnswer[] = [];
    fixture.componentInstance.submit.subscribe((answer) => submits.push(answer));
    fixture.detectChanges();
    return { fixture, submits };
  }

  function chipButtons(element: HTMLElement): HTMLButtonElement[] {
    return Array.from(element.querySelectorAll<HTMLButtonElement>('.word-bank .word-chip'));
  }

  function slotCells(element: HTMLElement): HTMLButtonElement[] {
    return Array.from(element.querySelectorAll<HTMLButtonElement>('.slot-cell button'));
  }

  function chipByText(element: HTMLElement, word: string): HTMLButtonElement {
    const chip = chipButtons(element).find((b) => b.textContent?.trim() === word);
    if (!chip) {
      throw new Error(`chip "${word}" not found in the word bank`);
    }
    return chip;
  }

  function placeWord(fixture: Fixture, word: string, slotIndex: number): void {
    const element = fixture.nativeElement as HTMLElement;
    chipByText(element, word).click();
    fixture.detectChanges();
    slotCells(element)[slotIndex].click();
    fixture.detectChanges();
  }

  beforeEach(() => {
    TestBed.configureTestingModule({ imports: [DragDropSentenceComponent] });
  });

  it('renders one chip per word and one slot per slot count', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;
    expect(chipButtons(element)).toHaveLength(WORDS.length);
    expect(slotCells(element)).toHaveLength(4);
  });

  it('taps a word chip then a slot to place it', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    placeWord(fixture, 'She', 0);

    const slots = slotCells(element);
    expect(slots[0].textContent?.trim()).toBe('She');
    expect(slots[0].classList.contains('word-chip--placed')).toBe(true);
    expect(chipButtons(element)).toHaveLength(WORDS.length - 1);
    expect(chipButtons(element).some((b) => b.textContent?.trim() === 'She')).toBe(false);
  });

  it('announces placements through the ARIA live region', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;
    const live = element.querySelector('[role="status"]');
    expect(live).toBeTruthy();
    expect(live?.textContent?.trim()).toBe('');

    placeWord(fixture, 'She', 0);
    expect(live?.textContent).toContain('She placed in slot 1');
  });

  it('taps a placed chip to return it to the bank', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    placeWord(fixture, 'She', 0);
    const placedChip = slotCells(element)[0];
    expect(placedChip.classList.contains('word-chip--placed')).toBe(true);
    placedChip.click();
    fixture.detectChanges();

    expect(slotCells(element)[0].classList.contains('slot-empty')).toBe(true);
    expect(chipButtons(element)).toHaveLength(WORDS.length);
    expect(chipByText(element, 'She')).toBeTruthy();
    expect(element.querySelector('[role="status"]')?.textContent).toContain(
      'She returned to the word bank'
    );
  });

  it('builds the sentence in slot order and submits it', () => {
    const { fixture, submits } = setup();
    const element = fixture.nativeElement as HTMLElement;

    placeWord(fixture, 'She', 0);
    placeWord(fixture, 'is', 1);
    placeWord(fixture, 'my', 2);
    placeWord(fixture, 'sister', 3);

    const check = element.querySelector<HTMLButtonElement>('.check-btn');
    expect(check?.disabled).toBe(false);
    check?.click();

    expect(submits).toHaveLength(1);
    expect(submits[0]).toEqual({ slots: ['She', 'is', 'my', 'sister'] });
  });

  it('keeps Check disabled until every slot is filled', () => {
    const { fixture, submits } = setup();
    const element = fixture.nativeElement as HTMLElement;

    placeWord(fixture, 'She', 0);
    placeWord(fixture, 'is', 1);
    expect(element.querySelector<HTMLButtonElement>('.check-btn')?.disabled).toBe(true);

    // A partial board can never submit.
    element.querySelector<HTMLButtonElement>('.check-btn')?.click();
    expect(submits).toHaveLength(0);
  });

  it('replaces an occupied slot and returns the occupant to the bank', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    placeWord(fixture, 'She', 0);
    chipByText(element, 'is').click();
    fixture.detectChanges();
    slotCells(element)[0].click();
    fixture.detectChanges();

    expect(slotCells(element)[0].textContent?.trim()).toBe('is');
    expect(chipByText(element, 'She')).toBeTruthy();
    expect(chipButtons(element)).toHaveLength(WORDS.length - 1);
  });

  it('enables empty slots only while a chip is selected', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    expect(slotCells(element).every((slot) => slot.disabled)).toBe(true);

    chipByText(element, 'She').click();
    fixture.detectChanges();
    expect(slotCells(element).every((slot) => !slot.disabled)).toBe(true);

    // Tapping the selected chip again clears the selection.
    chipByText(element, 'She').click();
    fixture.detectChanges();
    expect(slotCells(element).every((slot) => slot.disabled)).toBe(true);
  });

  it('is keyboard operable: chips and slots are focusable buttons', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    const chips = chipButtons(element);
    expect(chips).toHaveLength(WORDS.length);
    for (const chip of chips) {
      expect(chip.tagName).toBe('BUTTON');
      chip.focus();
      expect(document.activeElement).toBe(chip);
    }

    // Selecting a chip enables the slots; they must be focusable too.
    chips[0].click();
    fixture.detectChanges();
    const slots = slotCells(element);
    expect(slots).toHaveLength(4);
    for (const slot of slots) {
      expect(slot.tagName).toBe('BUTTON');
      slot.focus();
      expect(document.activeElement).toBe(slot);
    }
  });

  it('freezes the board while locked (submission in flight)', () => {
    const { fixture } = setup(true);
    const element = fixture.nativeElement as HTMLElement;

    chipByText(element, 'She').click();
    fixture.detectChanges();
    expect(element.querySelector('[role="status"]')?.textContent?.trim()).toBe('');
    expect(chipButtons(element)[0].getAttribute('aria-pressed')).toBe('false');

    // Empty slots are disabled while locked, so a click cannot place anything.
    slotCells(element)[0].click();
    fixture.detectChanges();
    expect(slotCells(element)[0].textContent?.trim()).not.toBe('She');
    expect(element.querySelector<HTMLButtonElement>('.check-btn')?.disabled).toBe(true);
  });
});
