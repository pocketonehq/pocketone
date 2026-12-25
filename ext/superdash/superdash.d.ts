/** Types for the dashboard's plugins: folders of Pages files in `pb_pages/_superdash/`. */
declare namespace superdash {
  /** What a plugin's `+plugin.ts` exports. */
  interface Plugin {
    /** The plugin's places in the sidebar. Without any, its pages only have their addresses. */
    menu?: MenuItem[] | ((ctx: pages.Context) => MenuItem[]);
    /** Whether the signed-in account may open the plugin's pages and see it in the sidebar. Default: superusers only. */
    allow?: (ctx: pages.Context) => boolean;
  }

  /** An item in the sidebar, which plugins can share: each adds its own tabs. */
  interface MenuItem {
    /** The item's name: `Mail`, `Billing`, `System`, ..., or one of your own, which goes last under Features. */
    heading: string;
    /** Where these tabs go among the item's: lower first. Default 100. */
    order?: number;
    tabs: { label: string; /** The page in the plugin's folder. Default: its index. */ path?: string }[];
  }
}
