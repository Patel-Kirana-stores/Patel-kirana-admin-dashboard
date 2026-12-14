// UI state only: which tab is open and a request to focus the search box.
import type { Tab } from '../keyboard';

class Nav {
  tab = $state<Tab>('prices');
  /** bumped to ask the current screen to focus its search box */
  focusSearchRequest = $state(0);
  /** Ctrl+N was pressed; the Khata screen opens Add customer and clears it */
  newCustomerPending = $state(false);
  /** bumped by F3 or the Speak button: start or finish voice entry */
  voiceRequest = $state(0);

  show(tab: Tab): void {
    this.tab = tab;
  }

  focusSearch(): void {
    this.focusSearchRequest += 1;
  }

  voice(): void {
    this.voiceRequest += 1;
  }

  newCustomer(): void {
    this.tab = 'khata';
    this.newCustomerPending = true;
  }
}

export const nav = new Nav();
