import { render, screen } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { describe, expect, it } from 'vitest';
import EmptyState from './EmptyState.svelte';
import ErrorBanner from './ErrorBanner.svelte';

describe('EmptyState', () => {
  it('shows its text and an optional action', () => {
    const action = createRawSnippet(() => ({ render: () => '<button>Add product</button>' }));
    render(EmptyState, { text: 'No products yet.', action });
    expect(screen.getByText('No products yet.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Add product' })).toBeInTheDocument();
  });
});

describe('ErrorBanner', () => {
  it('announces the message', () => {
    render(ErrorBanner, { message: 'Something went wrong.' });
    expect(screen.getByRole('alert')).toHaveTextContent('Something went wrong.');
  });
});
