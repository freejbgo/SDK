import 'package:flutter/material.dart';

import 'shield_session.dart';

void main() {
  runApp(const ShieldExampleApp());
}

class ShieldExampleApp extends StatelessWidget {
  const ShieldExampleApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Shield SDK Example',
      theme: ThemeData(useMaterial3: true, colorSchemeSeed: Colors.blue),
      home: const HomePage(),
    );
  }
}

class HomePage extends StatefulWidget {
  const HomePage({super.key});

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  final _keyCtrl = TextEditingController();
  bool _busy = false;

  Future<void> _onBind() async {
    setState(() => _busy = true);
    final code = await ShieldSession.bind(_keyCtrl.text);
    if (!mounted) return;
    setState(() => _busy = false);
    if (code == 150) {
      debugPrint('盾就绪: ${ShieldSession.loopbackEndpoint}');
    }
  }

  @override
  void dispose() {
    _keyCtrl.dispose();
    ShieldSession.release();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final code = ShieldSession.lastCode;
    return Scaffold(
      appBar: AppBar(title: const Text('隧道绑定')),
      body: ListView(
        padding: const EdgeInsets.all(20),
        children: [
          const Text(
            '在绑定 AAR/xcframework 后，输入控制台下发的明文 key。'
            '与金盾官网示例不同：此处不在 main() 中 await 启动。',
          ),
          const SizedBox(height: 16),
          TextField(
            controller: _keyCtrl,
            decoration: const InputDecoration(
              labelText: 'Bootstrap key',
              border: OutlineInputBorder(),
            ),
            obscureText: true,
            enabled: !_busy,
          ),
          const SizedBox(height: 12),
          FilledButton(
            onPressed: _busy ? null : _onBind,
            child: Text(_busy ? '绑定中…' : '绑定隧道'),
          ),
          const SizedBox(height: 24),
          if (code != null) ...[
            Text('返回码: $code', style: Theme.of(context).textTheme.titleMedium),
            Text(_hintFor(code)),
            if (ShieldSession.isReady)
              SelectableText('Socket 目标: ${ShieldSession.loopbackEndpoint}'),
          ],
          const SizedBox(height: 32),
          const Text(
            '码表: 150 成功 · 0 隧道/网络失败 · 170 密钥无效 · 2 未链入 InstanceID',
            style: TextStyle(fontSize: 12, color: Colors.black54),
          ),
        ],
      ),
    );
  }

  String _hintFor(int code) {
    return switch (code) {
      150 => '成功。游戏 connect 到上面环回端口即可。',
      0 => '检查 SessionURL、节点与网络。',
      170 => '检查 key 与实例状态。',
      2 => '重新 bind AAR/xcframework 并注入 InstanceID。',
      _ => '未知码 $code',
    };
  }
}
