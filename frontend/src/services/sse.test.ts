import { describe, expect, it } from 'vitest';
import { readSSE } from './sse';

const bytes = (s: string) => new TextEncoder().encode(s);
const read = async (...chunks: (string | Uint8Array)[]) => {
  const body = new ReadableStream<Uint8Array>({
    start(c) {
      for (const chunk of chunks) c.enqueue(typeof chunk === 'string' ? bytes(chunk) : chunk);
      c.close();
    },
  });
  const events = [];
  for await (const e of readSSE(body)) events.push(e);
  return events;
};

describe('readSSE', () => {
  it('junta um evento dividido entre chunks', async () => {
    expect(await read('eve', 'nt: delta\nda', 'ta: {"text":"oi"}\n', '\n')).toEqual([{ event: 'delta', data: '{"text":"oi"}' }]);
  });

  it('separa vários eventos num chunk', async () => {
    expect(await read('event: a\ndata: 1\n\nevent: b\ndata: 2\n\n')).toEqual([{ event: 'a', data: '1' }, { event: 'b', data: '2' }]);
  });

  it('não quebra acento cortado no meio', async () => {
    const all = bytes('data: decisão\n\n');
    const cut = all.indexOf(0xc3) + 1;
    expect(await read(all.slice(0, cut), all.slice(cut))).toEqual([{ event: 'message', data: 'decisão' }]);
  });

  it('aceita \\r\\n, inclusive cortado entre chunks, e ignora comentários', async () => {
    expect(await read(': ping\r\n\r\nevent: a\r', '\ndata: 1\r\n\r', '\n')).toEqual([{ event: 'a', data: '1' }]);
  });

  it('descarta o evento incompleto no fim', async () => {
    expect(await read('event: done\ndata: {"a"')).toEqual([]);
  });
});
