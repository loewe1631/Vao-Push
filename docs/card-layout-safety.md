# Card layout safety and widget refresh in 1.3.0

The published design and state snapshot formats remain v3 and v1. Clients that declare design support for v2 receive the saved v2 fallback for a v3 design. Requests without a recognized declaration receive the v1 default layout.

## Review and publish a card

Choose a widget family and a client in the Studio preview. The preview identifies horizontal and vertical overflow and reports potentially oversized text by node ID. The size table contains a reference from the iPhone Air clipping incident and estimates for other families. Measure the actual WidgetKit content area on the target device before treating a size estimate as device evidence.

The publication check reports a severity and, for layout risks, the effective widget family, client schema and node ID. For the large incident reference, a long text value inside a fixed-width container is blocked when its conservative Han text measurement exceeds the available width. Explicit component, spacing and padding bounds can also block publication. Other size estimates and potential clipping are advisory. Drafts can still be saved while correcting them.

The server repeats these checks when publishing, including requests without the optional publication check token. The publication transaction holds the current stream state through its decision. An existing published card continues to use its current revision when a new publication fails.

The native renderer fits rows to their proposed content space and gives short badges and numeric columns a bounded width. Text wraps or truncates within its column. Trends yield space to readable text. The footer retains a higher layout priority when height is limited. Review long source values, local font-size changes and both appearances on the physical device.

## Move strategy paragraphs out of the market list

The synthetic fixtures in `ios/VaoPush/VaoPushTests/Fixtures` cover the old design and a v3 design with separate market and strategy sections. The list uses item fields. Its sibling strategy sections read `fields.analysis` and `fields.trigger` from the root. The conditions hide an entire empty strategy section. Asset rows use `fields.market_title` to exclude legacy strategy items before applying the row limit.

Keep compatibility data during migration. First save the existing design and record bindings, per-size adjustments and source revisions. Then test both the current and the proposed design on a synthetic source. The upstream producer can add root strategy fields and an asset marker while keeping the original item fields and strategy rows. Publish the new design with compatible node IDs, types and a validated fallback. Verify the displayed card and the v1/v2 compatibility representations before removing any upstream data. Field removal depends on every active fallback and the recovery copy.

## Refresh and expiry

Vao Push provides an expiry entry using the last valid local snapshot when that snapshot has a future expiration. The expiry uses the original source timestamp and TTL. An expired entry shows a warning icon and readable source time. The provider requests its next timeline from WidgetKit and spaces out retries for unavailable or expired data.

Settings › Data and Sync includes **Sync and Request Widget Refresh**. The corresponding Shortcuts action uses the same sync implementation. Repeated requests share a running task. Enabled connections are synced into the shared cache, then Vao Push requests its widget timelines and reports how many connections synced. iOS schedules the actual redraw.

## Upgrade verification

Exercise the standard installer and signed Web updater in isolated instances before release. Check the official GitHub API adapter for installations that already have an operator override. Keep the application runtime, updater, published package and device build identities in the acceptance record. Backups and restores are scoped to the test instance. Rollback requires checking existing data and the active program version.
