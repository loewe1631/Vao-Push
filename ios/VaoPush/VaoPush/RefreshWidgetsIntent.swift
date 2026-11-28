import AppIntents
import VaoPushCore

enum WidgetRefreshOutcome: Equatable {
    case localUnavailable
    case requested(completed: Int, total: Int)

    var message: String {
        switch self {
        case .localUnavailable:
            VaoL10n.text("无法读取本地数据，请解锁后重试。")
        case .requested(_, 0):
            VaoL10n.text("没有启用的服务器。已请求系统刷新现有小组件。")
        case .requested(let completed, let total):
            VaoL10n.text("服务器同步完成 {0}/{1}。未完成的连接保留本机缓存。已请求系统刷新小组件。",
                String(completed), String(total))
        }
    }
}

struct RefreshWidgetsIntent: AppIntent {
    static let title: LocalizedStringResource = "Sync and Request Widget Refresh"
    static let description = IntentDescription("Sync enabled Vao Push servers and request a widget refresh from iOS.")
    static let openAppWhenRun = true

    @MainActor
    func perform() async throws -> some IntentResult & ProvidesDialog {
        let outcome = await PrototypeModel.shared.syncAndRequestWidgetRefresh()
        return .result(dialog: IntentDialog(stringLiteral: outcome.message))
    }
}
