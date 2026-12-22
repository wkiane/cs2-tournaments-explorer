import { describe, expect, it, vi } from 'vitest';
import { render } from '@testing-library/react';
import ToolCallChip from './ToolCallChip';

// JSON.parse, como na API: o valor vem do modelo e pode ser qualquer JSON.
const text = (input: string) =>
  render(<ToolCallChip call={{ name: 'search_matches', input: JSON.parse(input) }} />).container.textContent;

describe('ToolCallChip', () => {
  it('mostra texto, número, booleano e null como texto simples', () => {
    expect(text('{"a":"x","b":2,"c":false,"d":null}')).toBe('consultou search_matches · a: x, b: 2, c: false, d: null');
  });

  it('mostra objeto e lista como JSON', () => {
    expect(text('{"a":{"b":{"c":1}},"d":[1,"x",null]}')).toBe('consultou search_matches · a: {"b":{"c":1}}, d: [1,"x",null]');
  });

  it('não quebra com toString que não é função', () => {
    expect(text('{"event":{"toString":1},"l":[{"toString":1}]}')).toBe('consultou search_matches · event: {"toString":1}, l: [{"toString":1}]');
  });

  it('não quebra quando a serialização lança erro', () => {
    // JSON fundo demais estoura a pilha, mas o limite varia com o motor: o erro é forçado.
    const stringify = vi.spyOn(JSON, 'stringify').mockImplementation(() => {
      throw new RangeError('Maximum call stack size exceeded');
    });
    try {
      expect(text('{"a":[]}')).toBe('consultou search_matches · a: …');
    } finally {
      stringify.mockRestore();
    }
  });
});
