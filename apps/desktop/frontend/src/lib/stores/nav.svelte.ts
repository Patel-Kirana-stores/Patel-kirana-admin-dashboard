// UI state only: which tab is open and a request to focus the search box.
import type { Tab } from '../keyboard';

class Nav {
  tab = $state<Tab>('prices');
  /** bumped to ask the current screen to focus its search box */
  focusSearchRequest = $state(0);

  show(tab: Tab): void {
    this.tab = tab;
  }

  focusSearch(): void {
    this.focusSearchRequest += 1;
  }
}

export const nav = new Nav();
