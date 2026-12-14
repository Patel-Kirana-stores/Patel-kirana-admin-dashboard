// Amounts in words, Indian style ("one lakh twenty thousand rupees"), so an
// extra zero stands out at the review step: ₹1,200 reads "one thousand two
// hundred", not "one hundred twenty". Display only; Go owns the amount.

const ONES = [
  'zero', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten',
  'eleven', 'twelve', 'thirteen', 'fourteen', 'fifteen', 'sixteen', 'seventeen', 'eighteen', 'nineteen',
];
const TENS = ['', '', 'twenty', 'thirty', 'forty', 'fifty', 'sixty', 'seventy', 'eighty', 'ninety'];

function belowHundred(n: number): string {
  if (n < 20) return ONES[n] ?? '';
  const t = TENS[Math.floor(n / 10)] ?? '';
  return n % 10 === 0 ? t : `${t} ${ONES[n % 10] ?? ''}`;
}

/** wholeWords spells 0 ≤ n < 1,00,00,000 in the Indian system. */
export function wholeWords(n: number): string {
  if (!Number.isInteger(n) || n < 0 || n >= 1_00_00_000) return '';
  if (n === 0) return ONES[0] ?? '';
  const parts: string[] = [];
  const lakh = Math.floor(n / 1_00_000);
  const thousand = Math.floor((n % 1_00_000) / 1000);
  const hundred = Math.floor((n % 1000) / 100);
  const rest = n % 100;
  if (lakh) parts.push(`${belowHundred(lakh)} lakh`);
  if (thousand) parts.push(`${belowHundred(thousand)} thousand`);
  if (hundred) parts.push(`${ONES[hundred] ?? ''} hundred`);
  if (rest) parts.push(belowHundred(rest));
  return parts.join(' ');
}

/** rupeesInWords spells an amount in paise: "Twelve rupees fifty paise". */
export function rupeesInWords(paise: number): string {
  if (!Number.isInteger(paise) || paise <= 0) return '';
  const rupees = Math.floor(paise / 100);
  const p = paise % 100;
  const parts: string[] = [];
  if (rupees) parts.push(`${wholeWords(rupees)} ${rupees === 1 ? 'rupee' : 'rupees'}`);
  if (p) parts.push(`${wholeWords(p)} paise`);
  const s = parts.join(' ');
  return s.charAt(0).toUpperCase() + s.slice(1);
}
