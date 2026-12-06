import { TestBed } from '@angular/core/testing';
import { MatchingAnswer, MatchingPuzzleComponent } from './matching-puzzle.component';

type Fixture = ReturnType<typeof TestBed.createComponent<MatchingPuzzleComponent>>;

/**
 * T020: tapping a clue tile then a pronoun tile attempts a pair, correct
 * pairs lock visually, incorrect pairs reset with feedback (FR-016, FR-020,
 * FR-021).
 *
 * Per-attempt correctness is graded server-side only (the payload strips
 * pronouns, FR-005), so "lock" here means the candidate pairing snaps
 * together and "reset" means a conflicting combination releases the previous
 * pairing — both announced through the ARIA live region. The app is zoneless,
 * so every interaction is followed by `detectChanges()` to flush the render.
 */
describe('MatchingPuzzleComponent', () => {
  const CLUES = ['Maria', 'The dog', 'Carlos and I'];

  function setup(locked = false): { fixture: Fixture; submits: MatchingAnswer[] } {
    const fixture = TestBed.createComponent(MatchingPuzzleComponent);
    fixture.componentRef.setInput('clues', CLUES);
    fixture.componentRef.setInput('locked', locked);
    const submits: MatchingAnswer[] = [];
    fixture.componentInstance.submit.subscribe((answer) => submits.push(answer));
    fixture.detectChanges();
    return { fixture, submits };
  }

  function clueTile(element: HTMLElement, clue: string): HTMLButtonElement {
    const tile = Array.from(element.querySelectorAll<HTMLButtonElement>('.tile-col button')).find(
      (b) => b.textContent?.trim().startsWith(clue)
    );
    if (!tile) {
      throw new Error(`clue tile "${clue}" not found`);
    }
    return tile;
  }

  function pronounTile(element: HTMLElement, pronoun: string): HTMLButtonElement {
    const tile = Array.from(
      element.querySelectorAll<HTMLButtonElement>('.tile--pronoun')
    ).find((b) => b.textContent?.trim() === pronoun);
    if (!tile) {
      throw new Error(`pronoun tile "${pronoun}" not found`);
    }
    return tile;
  }

  function pair(fixture: Fixture, clue: string, pronoun: string): void {
    const element = fixture.nativeElement as HTMLElement;
    clueTile(element, clue).click();
    fixture.detectChanges();
    pronounTile(element, pronoun).click();
    fixture.detectChanges();
  }

  beforeEach(() => {
    TestBed.configureTestingModule({ imports: [MatchingPuzzleComponent] });
  });

  it('renders one clue tile per clue and one tile per pinned pronoun', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;
    for (const clue of CLUES) {
      expect(clueTile(element, clue)).toBeTruthy();
    }
    expect(element.querySelectorAll('.tile--pronoun')).toHaveLength(7);
  });

  it('taps a clue then a pronoun and locks the pair visually', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    pair(fixture, 'Maria', 'She');

    const clue = clueTile(element, 'Maria');
    expect(clue.classList.contains('tile--paired')).toBe(true);
    expect(clue.textContent).toContain('She');
    expect(clue.getAttribute('aria-label')).toContain('paired with She');
    expect(pronounTile(element, 'She').classList.contains('tile--used')).toBe(true);
  });

  it('resets the previous pairing when a pronoun is reused, with feedback', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    pair(fixture, 'Maria', 'She');
    pair(fixture, 'The dog', 'She');

    // Maria's pair released; The dog took the pronoun.
    expect(clueTile(element, 'Maria').classList.contains('tile--paired')).toBe(false);
    expect(clueTile(element, 'The dog').classList.contains('tile--paired')).toBe(true);
    expect(element.querySelector('[role="status"]')?.textContent).toContain('released');
  });

  it('tapping a paired clue releases the pair', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    pair(fixture, 'Maria', 'She');
    clueTile(element, 'Maria').click();
    fixture.detectChanges();

    expect(clueTile(element, 'Maria').classList.contains('tile--paired')).toBe(false);
    expect(pronounTile(element, 'She').classList.contains('tile--used')).toBe(false);
    expect(element.querySelector('[role="status"]')?.textContent).toContain('released');
  });

  it('asks for a clue before a pronoun is tapped first', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    pronounTile(element, 'She').click();
    fixture.detectChanges();

    expect(element.querySelectorAll('.tile--paired')).toHaveLength(0);
    expect(element.querySelector('[role="status"]')?.textContent).toContain('Choose a clue');
  });

  it('emits the full pairing in clue order once every clue is paired', () => {
    const { fixture, submits } = setup();
    const element = fixture.nativeElement as HTMLElement;

    const check = element.querySelector<HTMLButtonElement>('.check-btn');
    expect(check?.disabled).toBe(true);

    pair(fixture, 'Maria', 'She');
    pair(fixture, 'The dog', 'It');
    pair(fixture, 'Carlos and I', 'We');

    expect(check?.disabled).toBe(false);
    check?.click();

    expect(submits).toHaveLength(1);
    expect(submits[0]).toEqual({
      pairs: [
        { clue: 'Maria', pronoun: 'She' },
        { clue: 'The dog', pronoun: 'It' },
        { clue: 'Carlos and I', pronoun: 'We' },
      ],
    });
  });

  it('reset releases every pairing', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    pair(fixture, 'Maria', 'She');
    element.querySelector<HTMLButtonElement>('.ghost-btn')?.click();
    fixture.detectChanges();

    expect(element.querySelectorAll('.tile--paired')).toHaveLength(0);
    expect(element.querySelectorAll('.tile--used')).toHaveLength(0);
    expect(element.querySelector('[role="status"]')?.textContent).toContain('Board reset');
  });

  it('is keyboard operable: every tile is a focusable button', () => {
    const { fixture } = setup();
    const element = fixture.nativeElement as HTMLElement;

    const tiles = Array.from(element.querySelectorAll<HTMLButtonElement>('.tile-col button'));
    expect(tiles.length).toBeGreaterThanOrEqual(CLUES.length + 7);
    for (const tile of tiles) {
      expect(tile.tagName).toBe('BUTTON');
      tile.focus();
      expect(document.activeElement).toBe(tile);
    }
  });

  it('freezes the board while locked (submission in flight)', () => {
    const { fixture, submits } = setup(true);
    const element = fixture.nativeElement as HTMLElement;

    clueTile(element, 'Maria').click();
    fixture.detectChanges();
    expect(element.querySelector('[role="status"]')?.textContent?.trim()).toBe('');

    pair(fixture, 'Maria', 'She');
    expect(element.querySelectorAll('.tile--paired')).toHaveLength(0);
    expect(element.querySelector<HTMLButtonElement>('.check-btn')?.disabled).toBe(true);
    expect(submits).toHaveLength(0);
  });
});
