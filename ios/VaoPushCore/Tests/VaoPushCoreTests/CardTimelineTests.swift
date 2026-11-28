import Foundation
import Testing
@testable import VaoPushCore

struct CardTimelineTests {
    @Test func cachedSnapshotHasAnExpiryEntryAndKeepsItsSourceDate() throws {
        let start = try #require(ProtocolRules.date("2026-11-28T01:03:00Z"))
        let state = WidgetState(sourceUpdatedAt: "2026-11-28T01:03:00Z", fields: [:], validForSeconds: 90)
        let snapshot = StateSnapshot(streamID: "test", dataID: "test", revision: "1",
                                     receivedAt: "2026-11-28T01:03:00Z", state: state)
        let end = start.addingTimeInterval(90)
        let fresh = CardTimelineSchedule(snapshot: snapshot, available: true, now: start)
        #expect(fresh.staleEntryDate == end)
        #expect(!snapshot.isExpired(at: end.addingTimeInterval(-1)))
        #expect(snapshot.isExpired(at: end))
        #expect(CardTimelineSchedule(snapshot: snapshot, available: true, now: end).nextRefresh == end.addingTimeInterval(900))
        #expect(CardTimelineSchedule(snapshot: snapshot, available: false, now: start).staleEntryDate == nil)
        #expect(CardTimelineSchedule(snapshot: nil, available: true, now: start).staleEntryDate == nil)
        var noTTL = snapshot
        noTTL.state.validForSeconds = nil
        #expect(CardTimelineSchedule(snapshot: noTTL, available: true, now: start).staleEntryDate == nil)
        var recovered = snapshot
        recovered.state.sourceUpdatedAt = "2026-11-28T01:05:00Z"
        #expect(!recovered.isExpired(at: end))
    }
}
