#if os(iOS)
import SwiftUI

enum CardColumnRole: Int {
    case primary, compact, trend
}

struct CardColumnRoleKey: LayoutValueKey {
    static let defaultValue = CardColumnRole.primary
}

struct CardColumnAlignmentKey: LayoutValueKey {
    static let defaultValue = UnitPoint.leading
}

/// A card row measures intrinsic widths for preference, then places every child
/// in a finite column. A long fixed-width subtree cannot expand the row.
struct CardBoundedRow: Layout {
    var spacing: CGFloat

    private func columns(_ subviews: Subviews, width: CGFloat) -> ([CGFloat], CGFloat) {
        guard !subviews.isEmpty else { return ([], 0) }
        let gap = min(spacing, width / CGFloat(subviews.count * 3))
        let usable = max(0, width - CGFloat(subviews.count - 1) * gap)
        let sizes = subviews.map { min(usable, $0.sizeThatFits(.unspecified).width) }
        var result = Array(repeating: CGFloat.zero, count: subviews.count)
        let readable = subviews.indices.filter { subviews[$0][CardColumnRoleKey.self] != .trend }
        let compact = readable.filter { subviews[$0][CardColumnRoleKey.self] == .compact }
        let primary = readable.filter { subviews[$0][CardColumnRoleKey.self] == .primary }
        let trends = subviews.indices.filter { subviews[$0][CardColumnRoleKey.self] == .trend }
        let floor = usable / CGFloat(max(1, readable.count))
        for i in readable { result[i] = min(sizes[i], min(36, floor)) }
        var remaining = max(0, usable - result.reduce(0, +))
        // Short badges, icons and numbers keep their ideal width when it fits.
        let compactBudget = primary.isEmpty ? remaining : min(remaining, usable * 0.38)
        var compactRemaining = compactBudget
        for (offset, i) in compact.enumerated() {
            let extra = min(max(0, sizes[i] - result[i]), compactRemaining / CGFloat(compact.count - offset))
            result[i] += extra
            remaining -= extra
            compactRemaining -= extra
        }
        // Trend columns yield before text when readable columns are tight.
        let demand = primary.reduce(CGFloat.zero) { $0 + max(0, min(80, sizes[$1]) - result[$1]) }
        let trendBudget = remaining > demand + 20 ? min(remaining - demand, usable * 0.31) : 0
        for i in trends { result[i] = trendBudget / CGFloat(trends.count) }
        remaining -= trendBudget
        let flexible = primary.isEmpty ? (compact.isEmpty ? trends : compact) : primary
        let weight = flexible.reduce(CGFloat.zero) { $0 + max(1, CGFloat(subviews[$1].priority)) }
        for i in flexible { result[i] += remaining * max(1, CGFloat(subviews[i].priority)) / weight }
        return (result, gap)
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let ideal = subviews.reduce(CGFloat.zero) { $0 + $1.sizeThatFits(.unspecified).width }
        let width = max(0, proposal.width.flatMap { $0.isFinite ? $0 : nil } ?? ideal + CGFloat(max(0, subviews.count - 1)) * spacing)
        let (widths, _) = columns(subviews, width: width)
        let height = subviews.indices.map { i in
            widths[i] > 0 ? subviews[i].sizeThatFits(.init(width: widths[i], height: proposal.height)).height : 0
        }.max() ?? 0
        return CGSize(width: width, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let (widths, gap) = columns(subviews, width: bounds.width)
        var offset = bounds.minX
        for i in subviews.indices {
            let anchor = subviews[i][CardColumnAlignmentKey.self]
            subviews[i].place(at: .init(x: offset + widths[i] * anchor.x, y: bounds.midY), anchor: anchor,
                              proposal: .init(width: widths[i], height: bounds.height))
            offset += widths[i] + gap
        }
    }
}

/// Constrains fixed-size leaves and padding to the parent's measured space.
struct CardNodeBounds: Layout {
    var alignment: UnitPoint

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let content = subviews.first else { return .zero }
        let natural = content.sizeThatFits(proposal)
        let width = proposal.width.flatMap { $0.isFinite ? max(0, $0) : nil } ?? natural.width
        let height = proposal.height.flatMap { $0.isFinite ? min(natural.height, max(0, $0)) : nil } ?? natural.height
        return .init(width: width, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard bounds.width > 0, bounds.height > 0 else { return }
        subviews.first?.place(at: .init(x: bounds.minX + bounds.width * alignment.x, y: bounds.minY),
                              anchor: .init(x: alignment.x, y: 0),
                              proposal: .init(width: bounds.width, height: bounds.height))
    }
}
#endif
