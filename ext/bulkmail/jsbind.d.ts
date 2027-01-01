// ---- ext/bulkmail: $bulkmail ----

/** Bulk Mail's types: who a campaign goes to (an audience) and a rendered preview. */
declare namespace bulkmail {
  /** Who a campaign goes to: records of a collection, or a read-only SQL query. */
  type Audience = { collection: string; filter?: string; email_field?: string } | { sql: string };
  /** Who a mail template goes to: a record, an address, a filter with bound params, or a list of these. */
  type To =
    | core.Record
    | string
    | { collection: string; filter?: string; params?: { [name: string]: any }; email_field?: string }
    | { collection: string; id: string; email_field?: string }
    | Array<core.Record | string | { collection: string; filter?: string; params?: { [name: string]: any }; id?: string; email_field?: string }>;
  interface Preview {
    to: string;
    from: string;
    subject: string;
    html: string;
    text: string;
    headers: { [key: string]: string };
  }
}

/**
 * Bulk mail: campaigns, and mail templates that code sends. To react to its activity, use record hooks on its collections, e.g.
 * `onRecordAfterCreateSuccess(e => ..., "_bulkmail_suppressions")`.
 *
 * @group PocketOne
 */
declare var $bulkmail: {
  /** Starts a campaign (at most limit sends; 0 = all); returns the campaign record. */
  start(id: string, limit?: number): core.Record;
  /** Stops sending (or a scheduled start) until resume; returns the campaign record. */
  pause(id: string): core.Record;
  /** Continues a paused campaign; returns the campaign record. */
  resume(id: string): core.Record;
  /** Stops a campaign for good: recipients still queued are marked skipped. Returns the campaign record. */
  cancel(id: string): core.Record;
  /** Sends one test message (to the given address, or the sender). */
  test(id: string, to?: string): void;
  /** Renders the campaign for one recipient. */
  preview(id: string, email?: string): bulkmail.Preview;
  /** Counts an audience: total, how many are suppressed, and a few sample addresses. */
  count(audience: bulkmail.Audience): { count: number; suppressed: number; sample: string[] };
  /** Adds the address to the suppression list (or updates its reason), so campaigns skip it. Fires no hooks: unsubscribe does. */
  suppress(email: string, reason?: string): core.Record;
  /** Takes the address off the suppression list, so campaigns reach it again. */
  unsuppress(email: string): void;
  /** Whether campaigns skip the address (it's on the suppression list). */
  isSuppressed(email: string): boolean;
  /** Suppresses the address and fires the unsubscribe hooks. */
  unsubscribe(email: string, campaignId?: string): void;
  /** The address's unsubscribe link, as every campaign message and its List-Unsubscribe header carry it. */
  unsubscribeURL(email: string, campaignId?: string): string;
  /** The address's email preferences link: every topic, to tick on or off. */
  settingsURL(email: string): string;
  /**
   * Sends a mail template (by name or id) to whoever `to` names: a record (its email field; `{{record.*}}` renders
   * from it), an email address, a filter (`{ collection, filter, params }`, params bound as `{:name}`), or an array of
   * these. A `key` makes it once per (template, key, address): a repeat queues nothing and counts as skipped. `vars`
   * merge over the template's defaults; `hold` ("10m", "2h"; default none) delays the sends, cancelable under the
   * template's Sends. It only writes rows: inside a transaction it's part of it, and a rollback sends nothing. Throws when the template isn't transactional and the postal address isn't set.
   */
  send(template: string, opts: {
    to: bulkmail.To;
    key?: string;
    vars?: { [name: string]: any };
    hold?: string | number;
  }): { queued: number; skipped: number };
  /** Sending limits: messages per second, per day (0: no daily limit, -1: may not send), and sent today. */
  limits(): { rate: number; daily: number; sentToday: number };
};
