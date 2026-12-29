library;

import 'package:flutter/services.dart';

/// clink 风格 Clink 启动（单 key；[instanceId] 可选，供 v1 Init 迁移期使用）。
class Clink {
  static const MethodChannel _channel = MethodChannel('com.shield/clink');

  /// 与金盾 `clinkStart(key)` 对齐。返回 **150** 成功、**0** 网络/隧道失败、**170** 密钥无效、**2** 未链入 InstanceID。
  static Future<int> start(String key, {String? instanceId}) async {
    final ret = await _channel.invokeMethod<int>('clinkStart', <String, dynamic>{
      'key': key,
      if (instanceId != null) 'instanceId': instanceId,
    });
    return ret ?? 0;
  }

  static Future<int> stop() async {
    final ret = await _channel.invokeMethod<int>('clinkStop');
    return ret ?? 0;
  }

  static Future<int> runState() async {
    final ret = await _channel.invokeMethod<int>('dunGetRunState');
    return ret ?? 0;
  }

  /// 对应 dunGetCurrentTCPPort；游戏连 `127.0.0.1` + 返回值。
  static Future<int> localPort(int index) async {
    final ret = await _channel.invokeMethod<int>('localPort', <String, dynamic>{'index': index});
    return ret ?? 0;
  }

  static Future<int> currentTcpPort({String ip = '127.0.0.1', required int port}) async {
    final ret = await _channel.invokeMethod<int>('dunGetCurrentTCPPort', <String, dynamic>{
      'ip': ip,
      'port': port,
    });
    return ret ?? 0;
  }
}
