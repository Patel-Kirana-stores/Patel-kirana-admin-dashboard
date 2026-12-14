// Strings for restoring a shop from the cloud copy (AGENTS.md §11), kept
// apart from en.ts so they load only on the first-run screen (§6.3).
const count = (n: number, one: string, many: string) => `${n.toLocaleString('en-IN')} ${n === 1 ? one : many}`;

export const restoreText = {
  offer: 'Moving to a new laptop?',
  offerLink: 'Restore your shop from the cloud copy',
  restored: 'Your shop is back from the cloud copy. Choose a login to open it on this laptop.',
  title: 'Restore from the cloud copy',
  intro: 'Brings back every customer, khata entry and product saved in your Supabase cloud copy. Use it only on the new laptop, and stop using the old one.',
  url: 'Connection string',
  urlHint: 'In Supabase: Connect > Session pooler. Paste it with your database password in it.',
  urlInvalid: 'Paste the whole string. It starts with postgresql://',
  find: 'Find my shop',
  finding: 'Looking…',
  pick: 'Shop to restore',
  shopLine: (customers: number, entries: number) =>
    `${count(customers, 'customer', 'customers')} · ${count(entries, 'khata entry', 'khata entries')}`,
  lastEntry: (when: string) => `Last entry ${when}`,
  noEntries: 'No khata entries yet',
  restore: 'Restore this shop',
  restoring: 'Bringing your shop back… This takes less than a minute.',
  doneTitle: 'Your shop is restored',
  done: (customers: number, entries: number, products: number) =>
    `${count(customers, 'customer', 'customers')}, ${count(entries, 'khata entry', 'khata entries')} and ${count(products, 'product', 'products')} are back, checked against the cloud copy.`,
  balance: (b: string) => `Khata total: ${b}`,
  restartHint: 'The app closes and opens again to finish. Then choose your login.',
  restart: 'Restart the app',
  back: 'Back',
} as const;
