import { describe, expect, it } from 'vitest';
import { plainText } from './plainText';

describe('plainText', () => {
  it('tira as marcas e mantém o texto', () => {
    const md = '## Final\n\nA **FURIA** venceu *bem*, ver [HLTV](https://x).\n\n| Mapa | Placar |\n|---|---|\n| Nuke | 13-10 |\n\n> `ok`';
    expect(plainText(md)).toBe('Final\nA FURIA venceu bem, ver HLTV.\nMapa, Placar\nNuke, 13-10\nok');
  });

  it('não mexe em asterisco de conta', () => {
    expect(plainText('2*1 e 3*0')).toBe('2*1 e 3*0');
  });
});
