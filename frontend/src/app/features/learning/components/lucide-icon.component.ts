import { Component, computed, input } from '@angular/core';

/**
 * Icon names used across the learning UI. `lucide-angular` as installed is
 * NgModule-based and incompatible with Angular 22 standalone-only (plan,
 * Complexity Tracking), so this standalone component renders inline lucide
 * SVG path data instead — no new dependency.
 */
export type LucideIconName = 'speaker' | 'check' | 'cross' | 'hint' | 'arrow' | 'reset';

/** Inline lucide glyph path data (24x24 viewBox, stroke-based). */
const ICON_PATHS: Record<LucideIconName, string[]> = {
  // lucide "volume-2" (speaker)
  speaker: [
    'M11 5 6 9 2 9 2 15 6 15 11 19 11 5',
    'M15.54 8.46a5 5 0 0 1 0 7.07',
    'M19.07 4.93a10 10 0 0 1 0 14.14',
  ],
  // lucide "check"
  check: ['M20 6 9 17l-5-5'],
  // lucide "x" (cross)
  cross: ['M18 6 6 18', 'm6 6 12 12'],
  // lucide "lightbulb" (hint)
  hint: [
    'M15 14c.2-1 .7-1.7 1.5-2.5 1-.9 1.5-2.2 1.5-3.5A6 6 0 0 0 6 8c0 1 .2 2.2 1.5 3.5.7.7 1.3 1.5 1.5 2.5',
    'M9 18h6',
    'M10 22h4',
  ],
  // lucide "arrow-right"
  arrow: ['M5 12h14', 'm12 5 7 7-7 7'],
  // lucide "rotate-ccw" (reset)
  reset: ['M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8', 'M3 3v5h5'],
};

/**
 * Renders one of the handful of lucide icons the learning UI needs as an
 * inline SVG. Decorative by default (`aria-hidden`): surrounding buttons
 * carry the accessible name.
 */
@Component({
  selector: 'app-lucide-icon',
  template: `
    <svg
      class="lucide-icon"
      [attr.width]="size()"
      [attr.height]="size()"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
      focusable="false"
    >
      @for (d of paths(); track d) {
        <path [attr.d]="d"></path>
      }
    </svg>
  `,
  styles: [
    `
      :host {
        display: inline-flex;
      }
      .lucide-icon {
        display: block;
      }
    `,
  ],
})
export class LucideIconComponent {
  /** Which lucide glyph to render. */
  readonly name = input.required<LucideIconName>();

  /** Icon size in pixels (square). */
  readonly size = input(20);

  protected readonly paths = computed(() => ICON_PATHS[this.name()]);
}