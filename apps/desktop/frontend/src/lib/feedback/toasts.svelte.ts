// Toast notifications (DESIGN.md §7): short confirmations and errors in the
// bottom-right corner. One place for every "it worked" and "it didn't".

export type ToastTone = 'success' | 'error' | 'warning' | 'info';

export interface ToastAction {
  label: string;
  run: () => void;
}

export interface Toast {
  id: number;
  tone: ToastTone;
  text: string;
  /** a second, quieter line */
  detail: string;
  action: ToastAction | null;
  /** a second button, e.g. WhatsApp beside Undo */
  second: ToastAction | null;
}

export interface ToastInput {
  tone?: ToastTone;
  text: string;
  detail?: string;
  action?: ToastAction;
  second?: ToastAction;
  /** ms before it hides itself; errors stay longer */
  duration?: number;
}

/** How long each tone stays, in ms. An Undo stays its full window. */
export const DURATIONS: Record<ToastTone, number> = { success: 4000, info: 4000, warning: 6000, error: 8000 };

/** At most this many toasts are on screen; the oldest goes first. */
export const MAX_TOASTS = 3;

export class Toasts {
  items = $state<Toast[]>([]);
  private next = 1;
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- timer handles are bookkeeping, never rendered
  private timers = new Map<number, ReturnType<typeof setTimeout>>();

  show(input: ToastInput): number {
    const tone = input.tone ?? 'success';
    const id = this.next++;
    const toast: Toast = { id, tone, text: input.text, detail: input.detail ?? '', action: input.action ?? null, second: input.second ?? null };
    this.items = [...this.items, toast];
    while (this.items.length > MAX_TOASTS) {
      const oldest = this.items[0];
      if (oldest) this.dismiss(oldest.id);
    }
    this.timers.set(
      id,
      setTimeout(() => {
        this.dismiss(id);
      }, input.duration ?? DURATIONS[tone]),
    );
    return id;
  }

  success(text: string, detail = ''): number {
    return this.show({ tone: 'success', text, detail });
  }

  error(text: string, detail = ''): number {
    return this.show({ tone: 'error', text, detail });
  }

  warning(text: string, detail = ''): number {
    return this.show({ tone: 'warning', text, detail });
  }

  dismiss(id: number): void {
    const t = this.timers.get(id);
    if (t !== undefined) clearTimeout(t);
    this.timers.delete(id);
    this.items = this.items.filter((x) => x.id !== id);
  }

  /** act runs a toast's action (or its second one) once and hides the toast. */
  act(id: number, second = false): void {
    const toast = this.items.find((x) => x.id === id);
    this.dismiss(id);
    (second ? toast?.second : toast?.action)?.run();
  }

  clear(): void {
    for (const t of this.items) this.dismiss(t.id);
  }
}

/** toasts is the app's one toast queue. */
export const toasts = new Toasts();
