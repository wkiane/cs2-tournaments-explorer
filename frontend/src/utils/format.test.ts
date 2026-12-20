import { describe, expect, it } from 'vitest';
import { formatMoney, formatPlacement } from './format';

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
});
