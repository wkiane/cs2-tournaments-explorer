import { afterEach, describe, expect, it, vi } from 'vitest';
import { sendChat } from './chatService';
import type { ChatMessage } from '../types/chat';

afterEach(() => vi.unstubAllGlobals());

const stub = (status: number, body: unknown) => {
  const fn = vi.fn().mockResolvedValue(new Response(JSON.stringify(body), { status }));
  vi.stubGlobal('fetch', fn);
  return fn;
};
const sent = (fn: ReturnType<typeof vi.fn>) => JSON.parse(fn.mock.calls[0][1].body as string);

describe('sendChat', () => {
  it('faz POST /chat e retorna a resposta', async () => {
    const fn = stub(200, { reply: 'oi', toolCalls: [{ name: 'list_events', input: {} }] });
    const res = await sendChat('abc', [{ role: 'user', content: 'olá' }]);
    expect(res.toolCalls[0].name).toBe('list_events');
    expect(fn.mock.calls[0][0]).toMatch(/\/chat$/);
    expect(fn.mock.calls[0][1].method).toBe('POST');
    expect(sent(fn)).toEqual({ sessionId: 'abc', messages: [{ role: 'user', content: 'olá' }] });
  });

  it('envia só as últimas 20, começando por user', async () => {
    const fn = stub(200, { reply: '', toolCalls: [] });
    const history: ChatMessage[] = Array.from({ length: 25 }, (_, i) => ({
      role: i % 2 === 0 ? 'user' : 'assistant',
      content: `m${i}`,
    }));
    await sendChat('abc', history);
    const { messages } = sent(fn);
    expect(messages).toHaveLength(19); // últimas 20 começam em assistant (m5), descarta-a
    expect(messages[0]).toEqual({ role: 'user', content: 'm6' });
    expect(messages.at(-1).content).toBe('m24');
  });

  it('trunca em 2000 e descarta assistant vazio', async () => {
    const fn = stub(200, { reply: '', toolCalls: [] });
    await sendChat('abc', [
      { role: 'user', content: 'a' },
      { role: 'assistant', content: 'x'.repeat(2500) },
      { role: 'user', content: 'b' },
      { role: 'assistant', content: '' },
      { role: 'user', content: 'c' },
    ]);
    const { messages } = sent(fn);
    expect(messages.map((m: ChatMessage) => m.content.length)).toEqual([1, 2000, 1, 1]);
  });

  it('propaga erro da API com código', async () => {
    stub(502, { error: { code: 'AI_ERROR', message: 'falhou' } });
    await expect(sendChat('abc', [{ role: 'user', content: 'x' }])).rejects.toMatchObject({ status: 502, code: 'AI_ERROR' });
  });
});
