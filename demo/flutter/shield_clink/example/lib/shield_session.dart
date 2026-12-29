import 'package:shield_clink/shield_clink.dart';

/// 本仓库推荐的 Flutter 接入方式：不在 `main()` 里阻塞启动 UI，由首屏或 Splash 调起盾。
class ShieldSession {
  ShieldSession._();

  static int? lastCode;
  static int listenPort = 0;

  /// 单参 clink 风格：链接期已注入 [InstanceID] 时用 [Clink.start]。
  static Future<int> bind(String bootstrapKey) async {
    final key = bootstrapKey.trim();
    if (key.isEmpty) {
      lastCode = 170;
      return 170;
    }
    final code = await Clink.start(key);
    lastCode = code;
    if (code == 150) {
      listenPort = await Clink.localPort(0);
    } else {
      listenPort = 0;
    }
    return code;
  }

  static Future<void> release() => Clink.stop();

  static bool get isReady => lastCode == 150 && listenPort > 0;

  /// 游戏 TCP 仍只连环回地址。
  static String get loopbackEndpoint =>
      isReady ? '127.0.0.1:$listenPort' : '(not ready)';
}
