import 'package:beetty/core/models.dart';
import 'package:beetty/theme/beetty_theme.dart';
import 'package:beetty/ui/feed_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

StoredMessage _message() {
  return StoredMessage(
    dedupeKey: 'test:1',
    id: '1',
    topic: 'beetty/share',
    topicLabel: 'Share',
    title: 'A link',
    body: 'https://example.com',
    rawPayload: '{"clientId":"beetty-a","message":"https://example.com"}',
    receivedAtEpochMillis: 0,
    retained: false,
  );
}

Widget _wrap({required bool showRawPayload}) {
  return MaterialApp(
    theme: buildBeettyTheme(),
    home: Scaffold(
      body: MessageDetail(
        message: _message(),
        showRawPayload: showRawPayload,
        onBack: null,
        onDismiss: (_) {},
      ),
    ),
  );
}

void main() {
  testWidgets('copy button puts the full body on the clipboard', (
    tester,
  ) async {
    final calls = <MethodCall>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        calls.add(call);
        return null;
      },
    );
    addTearDown(() {
      tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
        SystemChannels.platform,
        null,
      );
    });

    await tester.pumpWidget(_wrap(showRawPayload: false));
    await tester.tap(find.text('COPY'));
    await tester.pump();

    final copied = calls
        .where((call) => call.method == 'Clipboard.setData')
        .map((call) => (call.arguments as Map)['text'])
        .toList();
    expect(copied, ['https://example.com']);
    expect(find.text('Message body copied'), findsOneWidget);
  });

  testWidgets('detail page shows no schema info', (tester) async {
    await tester.pumpWidget(_wrap(showRawPayload: false));
    expect(find.text('SCHEMA'), findsNothing);
    expect(find.text('SCHEMA VALID'), findsNothing);
    expect(find.text('SCHEMA VALIDATION FAILED'), findsNothing);
    expect(find.textContaining('missing title'), findsNothing);
  });

  testWidgets('raw payload is hidden unless the topic opts in', (tester) async {
    await tester.pumpWidget(_wrap(showRawPayload: false));
    expect(find.text('RAW PAYLOAD'), findsNothing);
    expect(find.text('Show raw payload'), findsNothing);
  });

  testWidgets('opted-in payload starts collapsed and expands on tap', (
    tester,
  ) async {
    await tester.pumpWidget(_wrap(showRawPayload: true));
    expect(find.text('RAW PAYLOAD'), findsOneWidget);
    expect(find.text('Show raw payload'), findsOneWidget);
    expect(find.textContaining('beetty-a'), findsNothing);

    await tester.tap(find.text('Show raw payload'));
    await tester.pump();
    expect(find.text('Show raw payload'), findsNothing);
    expect(find.textContaining('beetty-a'), findsWidgets);
  });
}
