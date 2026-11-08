import 'package:flutter/material.dart';
import 'package:shield_clink/shield_clink.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  runApp(const ClinkExampleApp());
}

class ClinkExampleApp extends StatelessWidget {
  const ClinkExampleApp({super.key});

  @override
  Widget build(BuildContext context) {
    return const MaterialApp(
      title: 'Shield Clink Example',
      home: ClinkExamplePage(),
    );
  }
}

class ClinkExamplePage extends StatefulWidget {
  const ClinkExamplePage({super.key});

  @override
  State<ClinkExamplePage> createState() => _ClinkExamplePageState();
}

class _ClinkExamplePageState extends State<ClinkExamplePage> {
  final _keyCtrl = TextEditingController();
  int? _lastCode;
  int _tcpPort = 0;
  String _status = '未启动';

  Future<void> _start() async {
    final key = _keyCtrl.text.trim();
    if (key.isEmpty) {
      setState(() {
        _lastCode = 170;
        _status = '密钥为空';
      });
      return;
    }
    setState(() => _status = '启动中…');
    final ret = await Clink.start(key);
    var port = 0;
    if (ret == 150) {
      port = await Clink.localPort(0);
    }
    if (!mounted) return;
    setState(() {
      _lastCode = ret;
      _tcpPort = port;
      _status = _labelForCode(ret);
    });
    if (ret == 150) {
      debugPrint('APP盾启动成功');
    }
  }

  String _labelForCode(int code) {
    return switch (code) {
      150 => '成功 — 请连 127.0.0.1 + 规则 localPort',
      0 => '网络不通或隧道失败',
      170 => '密钥无效',
      2 => '链接期未注入 InstanceID',
      _ => 'code $code',
    };
  }

  @override
  void dispose() {
    _keyCtrl.dispose();
    Clink.stop();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Clink.start 示例')),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TextField(
              controller: _keyCtrl,
              decoration: const InputDecoration(
                labelText: 'Bootstrap key（金盾单参）',
                border: OutlineInputBorder(),
              ),
              obscureText: true,
            ),
            const SizedBox(height: 12),
            FilledButton(onPressed: _start, child: const Text('Clink.start')),
            const SizedBox(height: 16),
            Text('返回值: ${_lastCode ?? '—'}'),
            Text('说明: $_status'),
            if (_lastCode == 150 && _tcpPort > 0)
              Text('连 127.0.0.1:$_tcpPort（localPort 0）'),
            const SizedBox(height: 24),
            const Text(
              '150=成功 · 0=网络不通 · 170=密钥无效 · 2=未链入 InstanceID\n'
              '构建 AAR/xcframework 时需 LDFLAGS 注入 SessionURL 与 InstanceID。',
              style: TextStyle(fontSize: 12, color: Colors.black54),
            ),
          ],
        ),
      ),
    );
  }
}
