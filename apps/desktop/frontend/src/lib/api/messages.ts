// Typed wrappers over the generated Messages service: Go words every
// WhatsApp message and opens the owner's WhatsApp with it typed in.
import { Messages } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type * as M from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type MessageView = M.MessageView;
export type DueRow = M.DueRow;
export type MessageLang = 'en' | 'mr';

/** MessageTarget picks a message: an entry's, or a reminder when entryId is ''. */
export interface MessageTarget {
  customerId: string;
  entryId: string;
}

/** preview words the message; lang '' means the language used last time. */
export function preview(t: MessageTarget, lang: MessageLang | ''): Promise<Result<MessageView>> {
  return call(() => Messages.Preview({ ...t, lang }));
}

/** open opens WhatsApp with the message typed in. It never sends. */
export function open(t: MessageTarget, lang: MessageLang): Promise<Result<MessageView>> {
  return call(() => Messages.Open({ ...t, lang }));
}

/** due lists customers owing for 30 days or more, longest first. */
export function due(): Promise<Result<DueRow[]>> {
  return call(async () => (await Messages.Due()) ?? []);
}
