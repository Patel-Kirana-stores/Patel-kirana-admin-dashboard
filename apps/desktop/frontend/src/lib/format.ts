// Display formatting that depends on the clock or the time zone. Amounts
// arrive already formatted from Go; times arrive in UTC and are shown in
// Asia/Kolkata here, at the UI edge (AGENTS.md §5.2).
import { en } from './i18n/en';

const ZONE = 'Asia/Kolkata';

const dayKey = new Intl.DateTimeFormat('en-CA', { timeZone: ZONE, year: 'numeric', month: '2-digit', day: '2-digit' });
const clock = new Intl.DateTimeFormat('en-GB', { timeZone: ZONE, hour: '2-digit', minute: '2-digit', hour12: false });
const dayMonth = new Intl.DateTimeFormat('en-GB', { timeZone: ZONE, day: 'numeric', month: 'short' });
const dayMonthYear = new Intl.DateTimeFormat('en-GB', { timeZone: ZONE, day: 'numeric', month: 'short', year: 'numeric' });
const year = new Intl.DateTimeFormat('en-GB', { timeZone: ZONE, year: 'numeric' });

/**
 * formatWhen shows a UTC time as DESIGN.md §4 asks: "Today 10:42",
 * "Yesterday", "8 Dec", "8 Dec 2025" (year only when not this year).
 */
export function formatWhen(iso: string, now: Date = new Date()): string {
  const t = new Date(iso);
  if (Number.isNaN(t.getTime())) return '';
  const day = dayKey.format(t);
  if (day === dayKey.format(now)) return `${en.product.today} ${clock.format(t)}`;
  if (day === dayKey.format(new Date(now.getTime() - 86_400_000))) return en.product.yesterday;
  return year.format(t) === year.format(now) ? dayMonth.format(t) : dayMonthYear.format(t);
}

/** formatDay names a day in full: "13 Dec 2026". */
export function formatDay(iso: string): string {
  const t = new Date(iso);
  return Number.isNaN(t.getTime()) ? '' : dayMonthYear.format(t);
}

/** checkedLabel is the "price checked" note on a result row. */
export function checkedLabel(days: number, stale: boolean): string {
  if (stale) return en.prices.checkPrice(days);
  return days === 0 ? en.prices.checkedToday : en.prices.checkedAgo(days);
}

/** formatPhone spaces a 10-digit mobile number the way it is read: 90000 00101. */
export function formatPhone(digits: string): string {
  return /^\d{10}$/.test(digits) ? `${digits.slice(0, 5)} ${digits.slice(5)}` : digits;
}
