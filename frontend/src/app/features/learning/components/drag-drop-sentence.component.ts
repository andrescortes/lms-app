import { CdkDrag, CdkDragDrop, CdkDropList, DragDropModule } from '@angular/cdk/drag-drop';
import {
  Component,
  afterRenderEffect,
  computed,
  ElementRef,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { LucideIconComponent } from './lucide-icon.component';

/** One draggable word chip; `id` keeps @for keys stable while chips move. */
export interface WordChip {
  readonly id: number;
  readonly word: string;
}

/** Pinned answer shape for `drag_drop_sentence` (grading contract). */
export interface DragDropAnswer {
  slots: (string | null)[];
}

let nextChipId = 0;

/** Moves one item from `from` to `to` in a copied array (bank reordering). */
function moveItem<T>(items: readonly T[], from: number, to: number): T[] {
  const copy = [...items];
  const [moved] = copy.splice(from, 1);
  copy.splice(to, 0, moved);
  return copy;
}

/**
 * Sentence-building game (FR-015): word-bank chips are dragged (CDK
 * drag-drop) or tapped into ordered drop slots. Tap-to-place works on touch
 * and keyboard — chips and slots are buttons, so Enter/Space activate them.
 *
 * The component never grades (FR-006): it emits the built sentence through
 * `submit` and the player hands it to `LessonPlayerStore` for server-side
 * grading. `locked` freezes the board once a submission is in flight or the
 * feedback banner is up (duplicate submissions are rejected with 409).
 */
@Component({
  selector: 'app-drag-drop-sentence',
  imports: [DragDropModule, LucideIconComponent, MatButtonModule],
  templateUrl: './drag-drop-sentence.component.html',
})
export class DragDropSentenceComponent {
  /** Word bank shown above the slots (payload `words`). */
  readonly words = input.required<string[]>();

  /** Number of ordered drop slots (payload `slots`). */
  readonly slots = input.required<number>();

  /** True while a submission is in flight or feedback is showing. */
  readonly locked = input(false);

  /** Emits the built sentence in the pinned `{slots: [...]}` shape. */
  readonly submit = output<DragDropAnswer>();

  private readonly host = inject(ElementRef<HTMLElement>);

  /** Chips currently in the word bank. */
  readonly bank = signal<WordChip[]>([]);

  /** One entry per slot; `null` = empty slot. */
  readonly placed = signal<(WordChip | null)[]>([]);

  /** Id of the chip selected for tap-to-place. */
  readonly selectedChipId = signal<number | null>(null);

  /** Live-region text for ARIA announcements (FR-021). */
  readonly announcement = signal('');

  /** After a placement the re-render destroys the focused button, so focus
   *  is restored to the next empty slot (or the same slot after a return). */
  private readonly focusSlotIndex = signal<number | null>(null);

  readonly selectedChip = computed(
    () => this.bank().find((chip) => chip.id === this.selectedChipId()) ?? null
  );

  readonly isComplete = computed(() => this.placed().every((chip) => chip !== null));

  constructor() {
    // Re-runs after every render while `focusSlotIndex` is set; the DOM at
    // this point already reflects the latest state.
    afterRenderEffect(() => {
      const index = this.focusSlotIndex();
      if (index === null) {
        return;
      }
      this.focusSlotIndex.set(null);
      const cell = this.host.nativeElement.querySelector(
        `[data-slot-index="${index}"]`
      ) as HTMLElement | null;
      (cell?.querySelector('button') as HTMLButtonElement | null)?.focus();
    });
  }

  ngOnInit(): void {
    // Inputs are set before ngOnInit; the player recreates this component
    // per exercise, so one-time initialization from inputs is correct.
    this.bank.set(this.words().map((word) => ({ id: nextChipId++, word })));
    this.placed.set(Array.from({ length: Math.max(0, this.slots()) }, () => null));
  }

  /** Tap a bank chip: select it for placement, or clear the selection. */
  toggleSelect(chip: WordChip): void {
    if (this.locked()) {
      return;
    }
    if (this.selectedChipId() === chip.id) {
      this.selectedChipId.set(null);
      this.announce('Selection cleared.');
      return;
    }
    this.selectedChipId.set(chip.id);
    this.announce(`${chip.word} selected. Now choose a slot.`);
  }

  /** Tap an empty slot: place the selected chip there (replacing any chip). */
  placeSelected(slotIndex: number): void {
    const chip = this.selectedChip();
    if (chip === null || this.locked()) {
      return;
    }
    this.moveChipToSlot(chip, slotIndex);
  }

  /** Tap a placed chip: return it to the word bank. */
  returnToBank(chip: WordChip): void {
    if (this.locked()) {
      return;
    }
    const slotIndex = this.placed().findIndex((placed) => placed?.id === chip.id);
    this.placed.update((slots) =>
      slots.map((placed) => (placed?.id === chip.id ? null : placed))
    );
    this.bank.update((list) =>
      list.some((existing) => existing.id === chip.id) ? list : [...list, chip]
    );
    this.selectedChipId.set(null);
    // The slot the chip just left is now empty — keep focus there.
    this.focusSlotIndex.set(slotIndex >= 0 ? slotIndex : null);
    this.announce(`${chip.word} returned to the word bank.`);
  }

  /** Slot click: with a chip selected, place/replace; otherwise return it. */
  onSlotClick(slotIndex: number): void {
    const chip = this.placed()[slotIndex];
    if (chip !== null && chip !== undefined && this.selectedChip() === null) {
      this.returnToBank(chip);
      return;
    }
    this.placeSelected(slotIndex);
  }

  onBankDrop(event: CdkDragDrop<WordChip[]>): void {
    if (this.locked()) {
      return;
    }
    const chip = event.item.data as WordChip;
    if (event.previousContainer === event.container) {
      // Reordered inside the bank.
      this.bank.set(moveItem(this.bank(), event.previousIndex, event.currentIndex));
      return;
    }
    // Dragged from a slot back into the bank.
    this.placed.update((slots) => slots.map((placed) => (placed?.id === chip.id ? null : placed)));
    this.bank.update((list) =>
      list.some((existing) => existing.id === chip.id) ? list : [...list, chip]
    );
    this.selectedChipId.set(null);
    this.announce(`${chip.word} returned to the word bank.`);
  }

  onSlotDrop(slotIndex: number, event: CdkDragDrop<WordChip | null>): void {
    if (this.locked()) {
      return;
    }
    const chip = event.item.data as WordChip;
    if (event.previousContainer === event.container) {
      return; // Dropped back onto its own slot.
    }
    const fromSlotIndex = this.placed().findIndex((placed) => placed?.id === chip.id);
    if (fromSlotIndex >= 0) {
      // Slot → slot: swap the two chips.
      const occupant = this.placed()[slotIndex] ?? null;
      this.placed.update((slots) =>
        slots.map((placed, index) => {
          if (index === fromSlotIndex) {
            return occupant;
          }
          return index === slotIndex ? chip : placed;
        })
      );
      this.announce(`${chip.word} moved to slot ${slotIndex + 1}.`);
      return;
    }
    // Bank → slot: place it (an occupant, if any, returns to the bank).
    this.moveChipToSlot(chip, slotIndex);
  }

  submitAnswer(): void {
    if (!this.isComplete() || this.locked()) {
      return;
    }
    this.submit.emit({ slots: this.placed().map((chip) => chip?.word ?? null) });
  }

  private moveChipToSlot(chip: WordChip, slotIndex: number): void {
    const occupant = this.placed()[slotIndex] ?? null;
    this.placed.update((slots) => slots.map((placed, i) => (i === slotIndex ? chip : placed)));
    this.bank.update((list) => {
      const withoutChip = list.filter((existing) => existing.id !== chip.id);
      return occupant ? [...withoutChip, occupant] : withoutChip;
    });
    this.selectedChipId.set(null);
    const nextEmpty = this.placed().findIndex((placed, i) => placed === null && i > slotIndex);
    this.focusSlotIndex.set(nextEmpty >= 0 ? nextEmpty : slotIndex);
    this.announce(
      occupant
        ? `${chip.word} placed in slot ${slotIndex + 1}; ${occupant.word} returned to the word bank.`
        : `${chip.word} placed in slot ${slotIndex + 1}.`
    );
  }

  private announce(message: string): void {
    this.announcement.set(message);
  }
}
