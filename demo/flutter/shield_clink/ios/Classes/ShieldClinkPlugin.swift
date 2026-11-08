import Flutter
import UIKit
import Mobile

public class ShieldClinkPlugin: NSObject, FlutterPlugin {
    private let shield = MobileShield()

    public static func register(with registrar: FlutterPluginRegistrar) {
        let channel = FlutterMethodChannel(name: "com.shield/clink", binaryMessenger: registrar.messenger())
        let instance = ShieldClinkPlugin()
        registrar.addMethodCallDelegate(instance, channel: channel)
    }

    public func handle(_ call: FlutterMethodCall, result: @escaping FlutterResult) {
        switch call.method {
        case "clinkStart":
            guard let args = call.arguments as? [String: Any],
                  let key = args["key"] as? String, !key.isEmpty else {
                result(170)
                return
            }
            let instanceId = args["instanceId"] as? String
            let code: Int
            if let id = instanceId, !id.isEmpty {
                code = shield.init(id, key: key)
            } else {
                code = shield.clinkInit(key)
            }
            result(code)
        case "clinkStop":
            result(shield.stop())
        case "dunGetRunState":
            result(shield.state())
        case "dunGetCurrentTCPPort":
            let args = call.arguments as? [String: Any] ?? [:]
            let ip = args["ip"] as? String ?? "127.0.0.1"
            let port = args["port"] as? Int ?? 0
            result(shield.resolveListenPort(ip, port: port))
        case "localPort":
            let args = call.arguments as? [String: Any] ?? [:]
            let index = args["index"] as? Int ?? 0
            result(shield.localPort(index))
        default:
            result(FlutterMethodNotImplemented)
        }
    }
}
