import { Service, signal } from '@angular/core';

/** Pinned pronunciation language for the learning module (FR-013). */
const TARGET_LANG = 'en-US';

/** Pinned slower playback rate for A1 beginners (FR-013). */
export const SLOW_SPEECH_RATE = 0.8;

/**
 * Wraps `window.speechSynthesis` for lesson pronunciation.
 *
 * - Speaks every text in an `en-US` voice when one is available.
 * - Supports a slower 0.8x rate option for A1 beginners.
 * - Degrades gracefully: when the API is missing or synthesis errors,
 *   `supported` flips to false and calls become silent no-ops instead of
 *   throwing, so the UI can hide or disable speaker controls.
 */
@Service()
export class SpeechService {
  /** True only while a usable speechSynthesis API is present on the host. */
  readonly supported = signal(this.detectSupport());

  /**
   * Speaks `text` aloud in en-US.
   * @param text The word or sentence to pronounce.
   * @param slow When true, plays at the pinned 0.8x slower rate.
   */
  speak(text: string, slow = false): void {
    const synth = this.synthesis;
    if (!this.supported() || synth === undefined || text.trim() === '') {
      return;
    }
    try {
      synth.cancel();
      const utterance = new SpeechSynthesisUtterance(text);
      utterance.lang = TARGET_LANG;
      const voice = this.findVoice(synth);
      if (voice !== null) {
        utterance.voice = voice;
      }
      utterance.rate = slow ? SLOW_SPEECH_RATE : 1;
      synth.speak(utterance);
    } catch {
      // Graceful degradation: stop offering speech instead of crashing the UI.
      this.supported.set(false);
    }
  }

  /** Stops any in-progress speech; safe to call when unsupported. */
  cancel(): void {
    try {
      this.synthesis?.cancel();
    } catch {
      this.supported.set(false);
    }
  }

  private get synthesis(): SpeechSynthesis | undefined {
    return typeof window === 'undefined' ? undefined : window.speechSynthesis;
  }

  private detectSupport(): boolean {
    try {
      const synth = this.synthesis;
      return synth !== undefined && typeof synth.speak === 'function';
    } catch {
      return false;
    }
  }

  private findVoice(synth: SpeechSynthesis): SpeechSynthesisVoice | null {
    try {
      const voices = synth.getVoices() ?? [];
      return (
        voices.find((voice) => voice.lang === TARGET_LANG) ??
        voices.find((voice) => voice.lang.toLowerCase().startsWith('en')) ??
        null
      );
    } catch {
      return null;
    }
  }
}
