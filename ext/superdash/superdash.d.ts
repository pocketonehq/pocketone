/** Types for pages in the dashboard: an app's folders in `pb_pages/_superdash/`, or an extension's. */
declare namespace superdash {
  /** What a folder's `+superdash.ts` exports: its place in the sidebar, and who may open its pages. */
  interface Options {
    /** The folder's places in the sidebar. Without any, its pages only have their addresses. */
    menu?: MenuItem[] | ((ctx: pages.Context) => MenuItem[]);
    /** Whether the signed-in account may open the folder's pages and see it in the sidebar. Default: superusers only. */
    allow?: (ctx: pages.Context) => boolean;
    /** What the folder puts on the dashboard's home page, for the accounts that may open its pages. */
    home?: (ctx: pages.Context) => HomeCard | HomeCard[] | undefined;
  }

  /** A card on the home page. */
  interface HomeCard {
    title: string;
    /** The page in the folder its title opens: `''` is the index. It can have a query. */
    path?: string;
    /** Set from path. */
    href?: string;
    /** Lower first. Default 100. */
    order?: number;
    /** Something that needs doing: a line in the list at the top of the page instead of a card. The title links to path, and content says why. */
    todo?: boolean;
    /** As wide as the page, for a chart or a table. */
    wide?: boolean;
    /** Made of the kit's components (`require('ui')`). */
    content: Content;
  }

  /** An item in the sidebar, which folders can share: each adds its own tabs. */
  interface MenuItem {
    /**
     * The item's name: `Mail`, `Billing`, ..., or one of your own, which goes last under Features. `Settings` is for pages
     * that set something up: it lists them by group.
     */
    heading: string;
    /**
     * The item's icon: a Lucide name such as `shopping-bag` (search them at /_/kit/icons), or the `<svg>` of your own.
     * When folders share an item, the first that names one sets it. The items with a fixed place have theirs already.
     */
    icon?: string;
    /** Where these tabs go among the item's: lower first. Default 100. */
    order?: number;
    /**
     * In Settings, the group these pages are listed in: `App` (the default), `Access`, `Mail`, `AI`, `Billing`,
     * `Search engines`, `Server`, or one of your own. An item with a group of the same name links to it.
     */
    group?: string;
    /** Without any, the folder's pages belong to the item but are only reached from its others. */
    tabs: { label: string; /** The page in the folder. Default: its index. */ path?: string }[];
  }

  /** What a kit function returns: HTML, written in a template with `<%- %>` or given to another function as content. */
  interface Html { __html: string; toString(): string }
  /** What goes inside: text (escaped), a function's result, or a list of them. */
  type Content = any;
  /** Any other option becomes an attribute of the element. */
  type Attrs = { [attribute: string]: any };
  type Tone = 'ok' | 'bad' | 'warn' | 'info';
  type Field = { label?: Content; help?: Content; error?: Content; id?: string; required?: boolean };
  type Control = Attrs & Field & { name?: string };
  type Option = string | { value: string; label?: Content };
  type Column = string | {
    label: Content; sort?: 'ascending' | 'descending' | ''; href?: string;
    numeric?: boolean; end?: boolean; nowrap?: boolean; clip?: boolean; unseen?: boolean;
  };
  type Row = Content[] | { cells: Content[]; id?: string; attrs?: Attrs };

  /** The dashboard's components, each shown at /_/kit/: `const ui: superdash.UI = require('ui')`. */
  interface UI {
    /** Text made safe to put in HTML of your own. */
    escape(s: any): string;
    /** Text that's HTML already, which the kit doesn't escape. */
    html(s: any): Html;
    /** An icon by its Lucide name, such as 'database'. With a label it's read out; without one it's decoration. */
    icon(name: string, label?: string): Html;
    /** Icons a page's script draws later with `uiIcon(name)`. Nothing is shown here. */
    icons(...names: string[]): Html;
    /** A button, or with href a link that looks like one. Without a label it's an icon alone, and title names it. */
    button(o: Attrs & { label?: Content; icon?: string; primary?: boolean; danger?: boolean; small?: boolean; href?: string }): Html;
    /** A link among a function's content, such as a table's cell. */
    link(label: Content, href: string, attrs?: Attrs): Html;
    /** A small form among a function's content. */
    form(attrs: Attrs, ...content: Content[]): Html;
    /** Text that matters less: smaller and grey. */
    muted(...content: Content[]): Html;
    /** A name as code writes it, such as a field's or a file's. */
    mono(text: Content): Html;
    /** What a page is for, in a sentence or two under its title. Most pages need none. */
    lead(...content: Content[]): Html;
    /** A row of buttons. */
    buttons(...content: Content[]): Html;
    /** A row above a table or a list: a search box, selects, buttons. `ui.spacer` pushes what follows to the right. */
    toolbar(...content: Content[]): Html;
    spacer: Html;
    /** A heading inside a page, with the buttons that go with it on its right. */
    heading(title: Content, ...actions: Content[]): Html;
    /** What a page that asks first ends with: the button that does it, and a way back. fields are sent along, hidden. */
    confirm(o: Attrs & { label?: Content; cancel: string; cancelLabel?: string; danger?: boolean; icon?: string; fields?: { [name: string]: any } }): Html;
    /** Tabs: links to pages side by side, one of them current. label names them for screen readers. */
    tabs(label: string, list: { label: Content; href: string; current?: boolean | 'page' | 'true' }[]): Html;
    /** One joined control that switches between ways to look at a page, below its tabs. */
    views(label: string, list: { label: Content; icon?: string; href: string; current?: boolean | 'page' | 'true' }[]): Html;
    /** A page's heading. The layout draws it; a page only calls this for a second one. */
    header(o: { title: Content; parents?: { label: Content; href: string }[]; level?: 1 | 2 }, ...actions: Content[]): Html;
    /** A label, the input given after the options, a line of help and what's wrong with it. id is the input's. */
    field(o: Field, ...control: Content[]): Html;
    /** A line of text, or with type a number, date, datetime-local, email, url, color, ... */
    input(o: Control): Html;
    /** Several lines of text. code: 'sql', 'filter', 'json' or 'html' colors it, and true is plain code. */
    textarea(o: Control & { value?: any; code?: boolean | string }): Html;
    /** One of several, from a list. */
    select(o: Control & { value?: string; options: Option[] }): Html;
    /** A box to tick. */
    checkbox(o: Control & { checked?: boolean }): Html;
    /** A switch: a setting that's on or off. It's sent like a checkbox. */
    toggle(o: Control & { checked?: boolean }): Html;
    /** One of a few, all shown. With many: true any number of them, and value is a list. */
    radios(o: Control & { value?: string | string[]; options: Option[]; many?: boolean }): Html;
    /** A file to upload. */
    file(o: Control): Html;
    /** A password, key or token. It's never sent back to the page: saved says there is one. */
    secret(o: Control & { saved?: boolean }): Html;
    /** A search box that sends the page's address again with ?q=. clear is where to go without the search. Inputs after the options are filters beside it: choosing one searches. */
    search(o: Attrs & { value?: string; name?: string; label?: string; placeholder?: string; clear?: string; fields?: { [name: string]: any } }, ...filters: Content[]): Html;
    /** Filters behind a button, for `ui.search`: several, or ones to type in. on is how many are in use. */
    filters(o: { on?: number; label?: string }, ...inputs: Content[]): Html;
    /** What can be done with a table's ticked rows, below it in the same form. It's there once one is ticked. */
    selected(...content: Content[]): Html;
    /**
     * A table in a frame that scrolls sideways. empty is what to say without rows; select adds boxes to tick rows with
     * (a row's id is the value); body is the attributes of its `<tbody>`.
     */
    table(o: Attrs & { columns: Column[]; rows: Row[]; empty?: Content; select?: { name: string; all: string }; body?: Attrs }): Html;
    /** Names and their values, such as one record's. A pair without a value is left out. */
    list(pairs: [Content, Content][]): Html;
    /** What's there instead of a list with nothing in it, and the buttons to add the first. */
    empty(o: { title: Content; text?: Content; icon?: string }, ...actions: Content[]): Html;
    /** A word or two about a thing's state. A tone gives it a color and a dot. */
    badge(label: Content, tone?: Tone): Html;
    /** A box that says something: 'bad' is a problem, 'ok' what was done, 'warn' a warning, 'info' a note. */
    notice(tone: Tone, ...content: Content[]): Html;
    /** A box around things that belong together. */
    card(title: Content, ...content: Content[]): Html;
    /** Cards side by side, as many as fit. */
    cards(...content: Content[]): Html;
    /** A number with its name, and a note under it. `ui.stats` puts several side by side. */
    stat(label: Content, value: Content, note?: Content): Html;
    stats(...content: Content[]): Html;
    /** Something that opens when its line is clicked. */
    details(summary: Content, ...content: Content[]): Html;
    /** A button that opens a list of buttons: the less usual things to do. It works without scripts. */
    menu(o: { label?: Content; icon?: string; title?: string; primary?: boolean }, ...items: Content[]): Html;
    /** A value with a button that copies it, such as an id. */
    copy(value: string, label?: string): Html;
    /** Code or other text as it's written, with a button to copy it. lang ('json', 'sql', 'filter', 'html') colors it. */
    code(text: string, o?: { lang?: string; id?: string; copy?: boolean }): Html;
    /** A bar chart. */
    chart(o: { title: string; points: { label: string; value: number; text?: string; href?: string }[] }): Html;
  }
}

/** What every folder's pages share. */
declare module 'api' {
  /** What the API said when it refused a change, for the page to show again. Anything but a refusal is thrown on. */
  export function refused(e: any): { problem: string; errors: { [path: string]: string } };
  /** A short fingerprint of a value: a form sends back the one it was drawn with, which tells whether something changed since. */
  export function print(value: any): string;
  /** What to say when something did. */
  export const meanwhile: string;
  /** 1234567 as 1,234,567. */
  export function num(n: number): string;
  /** 1 record, 2 records. */
  export function count(n: number, one: string, more?: string): string;
  /** 1.5 MB. */
  export function size(bytes: number): string;
  /** A date and time as PocketBase has it, in UTC, without the fraction of a second. */
  export function date(value: any): string;
  /** Text cut to max characters (120) with an ellipsis. */
  export function cut(text: string, max?: number): string;
  /** The page's address with some of its query changed. An empty value leaves that part out. */
  export function link(ctx: pages.Context, change: { [name: string]: string | number | undefined }): string;
}

/** Forms drawn from a list of fields, with `include('inputs', { fields, values, errors })`. */
declare module 'inputs' {
  export type Input = {
    /** The input's name. */
    key: string;
    label: string;
    type: 'text' | 'textarea' | 'code' | 'lines' | 'secret' | 'bool' | 'number' | 'select' | 'url' | 'email' | 'date' | 'color' | 'readonly' | 'heading';
    /** Colors a code input, on a page that has include('code'). */
    code?: 'sql' | 'filter' | 'json' | 'html';
    help?: string;
    placeholder?: string;
    options?: { value: string; label?: string }[];
    required?: boolean;
    /** The key of a bool: shown while it's on. */
    showIf?: string;
    /** What stops working without a secret. */
    onRemove?: string;
    min?: number;
    max?: number;
  };
  /** What was typed, on top of the values the form was drawn from. Only a number that isn't one is an error here. */
  export function read(ctx: pages.Context, fields: Input[], values: any): { values: any; errors: { [key: string]: string } };
}

/** The page of an extension's settings (settings/v1), with `include('settings')`. */
declare module 'settings' {
  export default function settings(extension: string): pages.Handlers;
}
