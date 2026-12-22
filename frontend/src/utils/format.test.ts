import { describe, expect, it } from 'vitest';
import { formatMoney, formatPlacement, formatTokens, formatTokensShort } from './format';

describe('format', () => {
  it('faixa de colocação', () => {
    expect(formatPlacement(1, 1)).toBe('1º');
    expect(formatPlacement(5, 8)).toBe('5º-8º');
    expect(formatPlacement(null, null)).toBe('Sem colocação');
  });
  it('prêmio', () => {
    expect(formatMoney(500000, 'USD')).toBe('$500,000');
    expect(formatMoney(null, 'USD')).toBeNull();
  });
  it('tokens por extenso e compacto', () => {
    // O Intl separa o número de "mil"/"mi" com espaço não separável.
    const short = (n: number) => formatTokensShort(n).replace(/\s/g, ' ');
    expect(formatTokens(1)).toBe('1 token');
    expect(formatTokens(3357)).toBe('3.357 tokens');
    expect(short(1)).toBe('1 token');
    expect(short(134)).toBe('134 tokens');
    expect(short(3357)).toBe('3,4 mil tokens');
    expect(short(1_200_000)).toBe('1,2 mi de tokens');
  });
});
