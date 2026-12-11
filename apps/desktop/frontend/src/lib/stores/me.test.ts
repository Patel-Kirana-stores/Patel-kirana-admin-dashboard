import { describe, expect, it } from 'vitest';
import { me } from './me.svelte';

describe('me store', () => {
  it('holds who is signed in and clears on lock', () => {
    me.set({ id: 'p1', name: 'Ramesh', role: 'owner' });
    expect(me.isOwner).toBe(true);
    expect(me.name).toBe('Ramesh');
    me.set({ id: 'p2', name: 'Sunil', role: 'helper' });
    expect(me.isOwner).toBe(false);
    me.set(null);
    expect(me.id).toBe('');
    expect(me.name).toBe('');
  });
});
