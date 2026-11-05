import Mobile
import Network
import SwiftUI

struct ContentView: View {
    @State private var instanceID = "550e8400-e29b-41d4-a716-446655440000"
    @State private var key = ""
    @State private var codeText = "Code: —"
    @State private var logLines: [String] = []
    @State private var isBusy = false
    @State private var pingTask: Task<Void, Never>?

    private let shield = MobileShield()

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    TextField("Instance ID", text: $instanceID)
                    SecureField("Key", text: $key)
                }
                Button("Init") {
                    startInit()
                }
                .disabled(isBusy)
                Text(codeText)
                    .font(.title3)
                Section("Tunnel log") {
                    ScrollView {
                        Text(logLines.joined(separator: "\n"))
                            .font(.system(.body, design: .monospaced))
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                    .frame(minHeight: 160)
                }
            }
            .navigationTitle("Shield Demo")
        }
        .onDisappear {
            pingTask?.cancel()
            _ = shield.stop()
        }
    }

    private func startInit() {
        pingTask?.cancel()
        isBusy = true
        logLines = []
        let instance = instanceID.trimmingCharacters(in: .whitespacesAndNewlines)
        let keyValue = key
        Task.detached {
            let code = Int(shield.init(instance, key: keyValue))
            await MainActor.run {
                codeText = "Code: \(code)"
                isBusy = false
            }
            guard code == 150 else { return }
            let port = Int(shield.localPort(0))
            guard port > 0 else {
                await appendLog("LocalPort(0) unavailable.")
                return
            }
            pingTask = Task.detached {
                while !Task.isCancelled {
                    do {
                        let line = try await pingOnce(port: port)
                        await appendLog(line)
                    } catch {
                        if !Task.isCancelled {
                            await appendLog(error.localizedDescription)
                        }
                    }
                    try? await Task.sleep(nanoseconds: 1_000_000_000)
                }
            }
        }
    }

    private func pingOnce(port: Int) async throws -> String {
        try await withCheckedThrowingContinuation { continuation in
            let tls = NWProtocolTLS.Options()
            sec_protocol_options_set_verify_block(
                tls.securityProtocolOptions,
                { _, _, complete in complete(true) },
                DispatchQueue.global()
            )
            let params = NWParameters(tls: tls, tcp: NWProtocolTCP.Options())
            let conn = NWConnection(
                host: NWEndpoint.Host("127.0.0.1"),
                port: NWEndpoint.Port(rawValue: UInt16(port))!,
                using: params
            )
            conn.stateUpdateHandler = { state in
                switch state {
                case .ready:
                    conn.send(content: Data("ping\n".utf8), completion: .contentProcessed { err in
                        if let err {
                            continuation.resume(throwing: err)
                            conn.cancel()
                            return
                        }
                        conn.receive(minimumIncompleteLength: 1, maximumLength: 256) { data, _, _, err in
                            conn.cancel()
                            if let err {
                                continuation.resume(throwing: err)
                            } else if let data {
                                let line = String(decoding: data, as: UTF8.self)
                                    .trimmingCharacters(in: .newlines)
                                continuation.resume(returning: line)
                            } else {
                                continuation.resume(throwing: URLError(.cannotParseResponse))
                            }
                        }
                    })
                case .failed(let err):
                    continuation.resume(throwing: err)
                default:
                    break
                }
            }
            conn.start(queue: DispatchQueue.global())
        }
    }

    @MainActor
    private func appendLog(_ line: String) {
        logLines.append(line)
    }
}

#Preview {
    ContentView()
}
