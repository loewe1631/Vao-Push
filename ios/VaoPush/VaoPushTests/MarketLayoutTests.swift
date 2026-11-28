import Foundation
import SwiftUI
import Testing
@testable import VaoPushCore

@MainActor
struct MarketLayoutTests {
    func fixture<T: Decodable>(_ name: String) throws -> T {
        let bundle = Bundle(for: FixtureAnchor.self)
        let url = try #require(bundle.url(forResource: name, withExtension: "json"))
        return try JSONDecoder().decode(T.self, from: Data(contentsOf: url))
    }

    @Test func archivedMarketLayoutsAtIncidentWidth() throws {
        let state: WidgetState = try fixture("market-state")
        let widths = try [10, 11].map { revision in
            let design: CardDesign = try fixture("market-v\(revision)")
            let card = RemoteCard(id: "synthetic", revision: String(revision), design: design)
            let snapshot = StateSnapshot(streamID: "synthetic", dataID: "synthetic", revision: "1",
                                         receivedAt: state.sourceUpdatedAt, state: state)
            let renderer = ImageRenderer(content: PublishedCardView(remote: card, state: snapshot, rowLimit: 12, family: "large"))
            renderer.proposedSize = ProposedViewSize(width: 314, height: 330)
            return try #require(renderer.uiImage).size.width
        }
        print("Market render widths at proposed 314pt (v10, v11): \(widths)")
        #expect(widths[0] <= 314)
        #expect(widths[1] <= 314)
    }

    @Test func growthAndSectionLayoutFitBoundedCanvas() throws {
        var state: WidgetState = try fixture("market-state")
        state.items?[2].fields["value"]?.value = .text(String(repeating: "长句🚀LONGVALUE", count: 24))
        state.items?[0].fields["change"]?.value = .text("-1234567890123456.78")
        for fixtureName in ["market-v10", "market-v11", "market-sections"] {
            let design: CardDesign = try fixture(fixtureName)
            try design.validate()
            var card = RemoteCard(id: "synthetic", revision: "1", design: design)
            var enlarged = NodeAdjustment()
            enlarged.fontSize = 24
            card.adjustments.nodes["row_value"] = enlarged
            let snapshot = StateSnapshot(streamID: "synthetic", dataID: "synthetic", revision: "2",
                                         receivedAt: state.sourceUpdatedAt, state: state)
            for (family, width, height, limit) in [("small", 134.0, 134.0, 1), ("medium", 314, 134, 3),
                                                    ("large", 314, 330, 12), ("extraLarge", 646, 330, 12)] {
                for mode in [ColorScheme.light, .dark] {
                    let renderer = ImageRenderer(content: PublishedCardView(remote: card, state: snapshot,
                        rowLimit: limit, family: family, displayDate: snapshot.expiresAt)
                        .environment(\.colorScheme, mode)
                        .background(mode == .dark ? Color.black : Color.white))
                    renderer.proposedSize = ProposedViewSize(width: width, height: height)
                    let image = try #require(renderer.uiImage)
                    #expect(image.size.width <= width)
                    #expect(image.size.height <= height)
                    let cg = try #require(image.cgImage)
                    let columns = cg.width, rows = cg.height
                    var pixels = [UInt8](repeating: 0, count: columns * rows * 4)
                    let ctx = try #require(CGContext(data: &pixels, width: columns, height: rows,
                        bitsPerComponent: 8, bytesPerRow: columns * 4, space: CGColorSpaceCreateDeviceRGB(),
                        bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
                    ctx.draw(cg, in: CGRect(x: 0, y: 0, width: columns, height: rows))
                    let hasExpiryText = stride(from: 0, to: pixels.count, by: 4).contains { i in
                        pixels[i] > 170 && pixels[i+1] > 50 && pixels[i+1] < 190 && pixels[i+2] < 75
                    }
                    #expect(hasExpiryText, "Expiry footer disappeared for \(fixtureName) / \(family)")
                }
            }
        }
    }
}

private final class FixtureAnchor {}
