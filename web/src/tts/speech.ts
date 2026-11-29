export interface SpeechSource {
  canSpeak(lang: string): Promise<boolean>;
  speak(text: string, lang: string, rate: number): Promise<void>;
}

function voices(): Promise<SpeechSynthesisVoice[]> {
  if (typeof speechSynthesis === 'undefined') {
    return Promise.resolve([]);
  }
  const now = speechSynthesis.getVoices();
  if (now.length > 0) {
    return Promise.resolve(now);
  }
  return new Promise((resolve) => {
    const done = () => resolve(speechSynthesis.getVoices());
    speechSynthesis.addEventListener('voiceschanged', done, { once: true });
    setTimeout(done, 1500);
  });
}

async function pickVoice(lang: string): Promise<SpeechSynthesisVoice | undefined> {
  const all = await voices();
  const wanted = lang.toLowerCase();
  const prefix = wanted.split('-')[0] ?? wanted;
  const matches = (v: SpeechSynthesisVoice) => {
    const code = v.lang.toLowerCase().replace('_', '-');
    return code === wanted || code.split('-')[0] === prefix;
  };
  const candidates = all.filter(matches);
  return candidates.find((v) => v.localService) ?? candidates[0];
}

function speechText(text: string): string {
  return text.replaceAll('#', '');
}

export function warmUpOnFirstTap(): void {
  if (typeof speechSynthesis === 'undefined') {
    return;
  }
  document.addEventListener('click', () => speechSynthesis.speak(new SpeechSynthesisUtterance('')), { once: true, capture: true });
}

export const speech: SpeechSource = {
  async canSpeak(lang) {
    return (await pickVoice(lang)) !== undefined;
  },
  async speak(text, lang, rate) {
    const voice = await pickVoice(lang);
    if (voice === undefined) {
      return;
    }
    if (speechSynthesis.speaking || speechSynthesis.pending || speechSynthesis.paused) {
      speechSynthesis.cancel();
    }
    const utterance = new SpeechSynthesisUtterance(speechText(text));
    utterance.voice = voice;
    utterance.lang = voice.lang;
    utterance.rate = rate;
    await new Promise<void>((resolve) => {
      utterance.onend = () => resolve();
      utterance.onerror = () => resolve();
      speechSynthesis.speak(utterance);
    });
  },
};
