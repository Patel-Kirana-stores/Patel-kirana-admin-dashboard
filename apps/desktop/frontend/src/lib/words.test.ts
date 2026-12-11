import { describe, expect, it } from 'vitest';
import { rupeesInWords, wholeWords } from './words';

describe('wholeWords', () => {
  it.each([
    [0, 'zero'],
    [7, 'seven'],
    [15, 'fifteen'],
    [40, 'forty'],
    [99, 'ninety nine'],
    [100, 'one hundred'],
    [120, 'one hundred twenty'],
    [1200, 'one thousand two hundred'],
    [12000, 'twelve thousand'],
    [100000, 'one lakh'],
    [120305, 'one lakh twenty thousand three hundred five'],
    [1000000, 'ten lakh'],
    [9999999, 'ninety nine lakh ninety nine thousand nine hundred ninety nine'],
  ])('%i → %s', (n, want) => {
    expect(wholeWords(n)).toBe(want);
  });

  it('refuses what it cannot spell', () => {
    expect(wholeWords(-1)).toBe('');
    expect(wholeWords(1.5)).toBe('');
    expect(wholeWords(1_00_00_000)).toBe('');
  });
});

describe('rupeesInWords', () => {
  it('spells rupees and paise, capitalised', () => {
    expect(rupeesInWords(12000)).toBe('One hundred twenty rupees');
    expect(rupeesInWords(120000)).toBe('One thousand two hundred rupees');
    expect(rupeesInWords(1250)).toBe('Twelve rupees fifty paise');
    expect(rupeesInWords(100)).toBe('One rupee');
    expect(rupeesInWords(5)).toBe('Five paise');
  });

  it('is empty for nothing', () => {
    expect(rupeesInWords(0)).toBe('');
    expect(rupeesInWords(-100)).toBe('');
    expect(rupeesInWords(1.5)).toBe('');
  });
});
