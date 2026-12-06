import { signal, Signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { vi } from 'vitest';
import { SpeechService } from '../../../core/services/speech.service';
import { SpeakButtonComponent } from './speak-button.component';

type Fixture = ComponentFixture<SpeakButtonComponent>;

/**
 * T041: tapping the speaker plays the text, the slow control switches to
 * 0.8x, and the controls are hidden when speech is unsupported with nothing
 * breaking (FR-013, US4 scenarios 1-3).
 */
describe('SpeakButtonComponent', () => {
  let speech: {
    supported: Signal<boolean>;
    speak: ReturnType<typeof vi.fn>;
    cancel: ReturnType<typeof vi.fn>;
  };
  let fixture: Fixture;

  function setup(supported: boolean): void {
    speech = { supported: signal(supported), speak: vi.fn(), cancel: vi.fn() };
    TestBed.configureTestingModule({
      imports: [SpeakButtonComponent],
      providers: [{ provide: SpeechService, useValue: speech }],
    });
    fixture = TestBed.createComponent(SpeakButtonComponent);
    fixture.componentRef.setInput('text', 'She is my sister.');
    fixture.detectChanges();
  }

  function buttons(): HTMLButtonElement[] {
    const root = fixture.nativeElement as HTMLElement;
    return Array.from(root.querySelectorAll<HTMLButtonElement>('button'));
  }

  it('tapping the speaker plays the text through SpeechService', () => {
    setup(true);

    const playButton = buttons()[0];
    expect(playButton).toBeTruthy();
    playButton.click();
    fixture.detectChanges();

    expect(speech.speak).toHaveBeenCalledWith('She is my sister.', false);
    expect(playButton.getAttribute('aria-label')).toContain('Play pronunciation of She is my sister.');
  });

  it('the slow control switches to the pinned 0.8x rate', () => {
    setup(true);

    const slowButton = buttons()[1];
    expect(slowButton).toBeTruthy();
    // The control surfaces the pinned rate to the learner.
    expect(slowButton.textContent).toContain('0.8x');
    slowButton.click();
    fixture.detectChanges();

    expect(speech.speak).toHaveBeenCalledWith('She is my sister.', true);
    // 0.8 is the service's pinned SLOW_SPEECH_RATE; the component delegates.
  });

  it('renders nothing and breaks nothing when speech is unsupported', () => {
    setup(false);

    expect(fixture.nativeElement.querySelector('.speak-controls')).toBeNull();
    expect(buttons()).toHaveLength(0);
    expect(speech.speak).not.toHaveBeenCalled();
  });

  it('offers exactly a normal and a slow control when supported', () => {
    setup(true);

    const controls = buttons();
    expect(controls).toHaveLength(2);
    expect(controls[0].getAttribute('aria-label')).toBe('Play pronunciation of She is my sister.');
    expect(controls[1].getAttribute('aria-label')).toBe(
      'Play pronunciation of She is my sister. at slow speed',
    );
    expect(fixture.nativeElement.querySelector('[role="group"]')).toBeTruthy();
  });
});
