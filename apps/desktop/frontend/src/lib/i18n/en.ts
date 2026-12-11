// Every string the UI shows lives here (AGENTS.md §11). Hindi follows in P1.
export const en = {
  brand: 'Patel Kirana Stores',
  nav: {
    label: 'Main',
    prices: 'Prices',
    khata: 'Khata',
  },
  prices: {
    searchLabel: 'Search products',
    searchPlaceholder: 'Search: surf, namak, biscuit',
    clearSearch: 'Clear search',
    empty: 'No products yet.',
  },
  khata: {
    customersHeading: 'Customers',
    searchLabel: 'Search customers',
    searchPlaceholder: 'Search customers',
    noCustomers: 'No customers yet.',
    pickCustomer: 'Pick a customer to see their khata.',
  },
  errors: {
    storage_unavailable:
      "Couldn't read the shop's data on this laptop. Close the app and open it again.",
    internal: 'Something went wrong. Close the app and open it again.',
  },
} as const;

export type ErrorCode = keyof typeof en.errors;
