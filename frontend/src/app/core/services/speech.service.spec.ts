import { SLOW_SPEECH_RATE, SpeechService } from './speech.service';

/** Minimal utterance stand-in; jsdom has no SpeechSynthesisUtterance. */
class FakeUtterance {
  text: string;
  lang = '';
  rate = 1;
  voice: SpeechSynthesisVoice | null = null;

  constructor(text: string) {
    this.text = text;
  }
}

type FakeSynth = {
  speak: ReturnType<typeof vi.fn>;
  cancel: ReturnType<typeof vi.fn>;
  getVoices: ReturnType<typeof vi.fn>;
};

/** Installs a controllable speechSynthesis fake and an utterance constructor. */
function installFakeSynth(voices: SpeechSynthesisVoice[] = []): FakeSynth {
  const synth: FakeSynth = {
    speak: vi.fn(),
    cancel: vi.fn(),
    getVoices: vi.fn(() => voices),
  };
  (window as unknown as { speechSynthesis?: unknown }).speechSynthesis =
    synth as unknown as SpeechSynthesis;
  vi.stubGlobal('SpeechSynthesisUtterance', FakeUtterance);
  return synth;
}

function clearFakeSynth(): void {
  delete (window as unknown as { speechSynthesis?: unknown }).speechSynthesis;
  vi.unstubAllGlobals();
}

function voice(lang: string): SpeechSynthesisVoice {
  return { lang } as SpeechSynthesisVoice;
}

/** The utterance object the fake synth received, if any. */
function spokenUtterance(synth: FakeSynth): FakeUtterance | undefined {
  return synth.speak.mock.calls[0]?.[0] as FakeUtterance | undefined;
}

/**
 * T040: pronunciation is requested in an en-US voice, the slow option pins
 * the 0.8x rate, and a missing or erroring speechSynthesis degrades without
 * throwing (FR-013, US4 scenarios 1-3).
 */
describe('SpeechService', () => {
  afterEach(() => {
    clearFakeSynth();
  });

  it('reports supported when speechSynthesis is present', () => {
    installFakeSynth();
    const service = new SpeechService();

    expect(service.supported()).toBe(true);
  });

  it('reports unsupported and no-ops when speechSynthesis is missing', () => {
    clearFakeSynth();
    const service = new SpeechService();

    expect(service.supported()).toBe(false);
    expect(() => service.speak('She')).not.toThrow();
    expect(() => service.cancel()).not.toThrow();
  });

  it('speaks the text in an en-US voice', () => {
    const enUs = voice('en-US');
    const synth = installFakeSynth([voice('en-GB'), enUs]);
    const service = new SpeechService();

    service.speak('She is my sister.');

    expect(synth.speak).toHaveBeenCalledTimes(1);
    // Any in-progress speech is cancelled before the new utterance.
    expect(synth.cancel).toHaveBeenCalledTimes(1);
    const utterance = spokenUtterance(synth);
    expect(utterance?.text).toBe('She is my sister.');
    expect(utterance?.lang).toBe('en-US');
    expect(utterance?.voice).toBe(enUs);
  });

  it('falls back to any en voice when no exact en-US match exists', () => {
    const enGb = voice('en-GB');
    const synth = installFakeSynth([enGb]);
    const service = new SpeechService();

    service.speak('He');

    expect(spokenUtterance(synth)?.voice).toBe(enGb);
  });

  it('keeps speaking when no English voice is available', () => {
    const synth = installFakeSynth([voice('es-ES')]);
    const service = new SpeechService();

    service.speak('He');

    expect(synth.speak).toHaveBeenCalledTimes(1);
    expect(spokenUtterance(synth)?.voice).toBeNull();
  });

  it('pins the 0.8x rate for the slow option and normal speed otherwise', () => {
    const synth = installFakeSynth();
    const service = new SpeechService();

    service.speak('She', true);
    expect(SLOW_SPEECH_RATE).toBe(0.8);
    expect(spokenUtterance(synth)?.rate).toBe(SLOW_SPEECH_RATE);

    synth.speak.mockClear();
    service.speak('She');
    expect(spokenUtterance(synth)?.rate).toBe(1);
  });

  it('degrades without throwing when synthesis errors', () => {
    const synth = installFakeSynth();
    synth.speak.mockImplementation(() => {
      throw new Error('synthesis failure');
    });
    const service = new SpeechService();
    expect(service.supported()).toBe(true);

    expect(() => service.speak('She')).not.toThrow();

    // The failure flips supported off; later calls are silent no-ops.
    expect(service.supported()).toBe(false);
    expect(() => service.speak('He')).not.toThrow();
    expect(synth.speak).toHaveBeenCalledTimes(1);
  });

  it('ignores empty or whitespace-only text', () => {
    const synth = installFakeSynth();
    const service = new SpeechService();

    service.speak('');
    service.speak('   ');

    expect(synth.speak).not.toHaveBeenCalled();
  });
});
