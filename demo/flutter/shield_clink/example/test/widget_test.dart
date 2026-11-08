import 'package:flutter_test/flutter_test.dart';

import 'package:clink_example/main.dart';

void main() {
  testWidgets('home page builds', (WidgetTester tester) async {
    await tester.pumpWidget(const ShieldExampleApp());
    expect(find.text('隧道绑定'), findsOneWidget);
  });
}
