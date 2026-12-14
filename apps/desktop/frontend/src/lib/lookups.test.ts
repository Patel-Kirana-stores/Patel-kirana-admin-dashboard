import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { LookupTracker } from './lookups';

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

describe('LookupTracker', () => {
  it('counts the top result once it has settled', () => {
    const record = vi.fn();
    const t = new LookupTracker(record, 1500);
    t.shown('sa', 'a');
    vi.advanceTimersByTime(1000);
    t.shown('salt', 'b'); // still typing: restarts the clock
    vi.advanceTimersByTime(1499);
    expect(record).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(record).toHaveBeenCalledExactlyOnceWith('b');
  });

  it('counts a product once per query, even if picked after settling', () => {
    const record = vi.fn();
    const t = new LookupTracker(record, 100);
    t.shown('salt', 'b');
    vi.advanceTimersByTime(100);
    t.picked('b');
    t.shown('salt', 'b');
    vi.advanceTimersByTime(100);
    expect(record).toHaveBeenCalledTimes(1);
    t.shown('sugar', 'b'); // a new query counts again
    vi.advanceTimersByTime(100);
    expect(record).toHaveBeenCalledTimes(2);
  });

  it('ignores empty queries and nothing shown, and stops on dispose', () => {
    const record = vi.fn();
    const t = new LookupTracker(record, 100);
    t.shown('', 'a');
    t.shown('salt', null);
    vi.advanceTimersByTime(500);
    t.shown('salt', 'a');
    t.dispose();
    vi.advanceTimersByTime(500);
    expect(record).not.toHaveBeenCalled();
  });
});
