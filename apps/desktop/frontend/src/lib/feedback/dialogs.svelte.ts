// Confirm and alert dialogs (DESIGN.md §7): every destructive or
// irreversible action asks first, and blocking errors explain themselves.
// ask() returns a promise, so callers read like plain code:
//   const r = await dialogs.ask({...}); if (!r.ok) return;

export type DialogTone = 'primary' | 'danger';

export interface AskOptions {
  title: string;
  /** one or two short sentences */
  body?: string;
  /** label: value lines shown in a box, e.g. the entry being reversed */
  facts?: [string, string][];
  confirm: string;
  cancel?: string;
  tone?: DialogTone;
  /** a required text field, e.g. the reason for a reversal */
  reason?: { label: string; placeholder?: string };
  /** a PIN field, e.g. the owner approving a helper's request */
  pin?: { label: string };
  /** only one button: an alert, not a question */
  alert?: boolean;
  /**
   * runs on confirm while the dialog stays open; a returned message is
   * shown in the dialog (e.g. "Wrong PIN") and the dialog stays up, null
   * closes it with ok. The action itself happens here, so a wrong PIN
   * doesn't lose the reason already typed.
   */
  check?: (a: Answer) => Promise<string | null>;
}

export interface Answer {
  ok: boolean;
  reason: string;
  pin: string;
}

export interface Request extends AskOptions {
  id: number;
  resolve: (a: Answer) => void;
}

export class Dialogs {
  current = $state<Request | null>(null);
  private queue: Request[] = [];
  private next = 1;

  ask(opts: AskOptions): Promise<Answer> {
    return new Promise((resolve) => {
      const req: Request = { ...opts, id: this.next++, resolve };
      if (this.current) this.queue.push(req);
      else this.current = req;
    });
  }

  /** alert shows a message with one OK button. */
  async alert(title: string, body: string, confirm = 'OK'): Promise<void> {
    await this.ask({ title, body, confirm, alert: true });
  }

  answer(a: Answer): void {
    const req = this.current;
    if (!req) return;
    this.current = this.queue.shift() ?? null;
    req.resolve(a);
  }

  cancel(): void {
    this.answer({ ok: false, reason: '', pin: '' });
  }
}

/** dialogs is the app's one dialog queue. */
export const dialogs = new Dialogs();
