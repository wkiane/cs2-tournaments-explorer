import { describe, expect, it } from 'vitest';
import { waitText } from './waitText';

describe('waitText', () => {
  it.each([
    [1, '1 s'],
    [59, '59 s'],
    [60, '1 min'],
    [61, '2 min'],
    [3540, '59 min'],
    [3599, '60 min'],
    [3600, '1 h'],
    [3601, '1 h 1 min'],
    [5400, '1 h 30 min'],
    [86400, '24 h'],
  ])('%i s -> %s', (s, text) => expect(waitText(s)).toBe(text));
});
