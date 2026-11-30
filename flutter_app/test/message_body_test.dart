import 'package:beetty/theme/beetty_theme.dart';
import 'package:beetty/ui/message_body.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _wrap(String body) {
  return MaterialApp(
    theme: buildBeettyTheme(),
    home: Scaffold(body: MessageBody(text: body)),
  );
}

void main() {
  testWidgets('plain text renders as a paragraph', (tester) async {
    await tester.pumpWidget(_wrap('https://example.com/shared-link'));
    expect(find.text('https://example.com/shared-link'), findsOneWidget);
  });

  testWidgets('markdown formatting renders without syntax litter', (
    tester,
  ) async {
    await tester.pumpWidget(_wrap('**bold** and `code`'));
    expect(find.textContaining('bold'), findsOneWidget);
    expect(find.textContaining('code'), findsOneWidget);
    expect(find.textContaining('**'), findsNothing);
    expect(find.textContaining('`'), findsNothing);
  });

  testWidgets('body text is selectable so long-press offers Copy', (
    tester,
  ) async {
    await tester.pumpWidget(_wrap('plain **markdown** body'));
    expect(find.byType(SelectableText), findsWidgets);
  });

  testWidgets('remote images are not fetched', (tester) async {
    await tester.pumpWidget(_wrap('![alt](https://example.com/x.png)'));
    expect(find.byType(Image), findsNothing);
  });

  test('a percent-encoded autolink opens as written', () {
    expect(
      linkUri('https://example.com/a%2520b', 'https://example.com/a%20b')
          .toString(),
      'https://example.com/a%20b',
    );
  });

  test('an explicit markdown link keeps its href', () {
    expect(
      linkUri('https://example.com/a%20b', 'click here').toString(),
      'https://example.com/a%20b',
    );
  });

  test('only http and https links open', () {
    expect(linkUri('javascript:alert(1)', 'x'), isNull);
    expect(linkUri(null, null), isNull);
  });

  testWidgets('tapping a percent-encoded link opens it once encoded', (
    tester,
  ) async {
    final launched = <String>[];
    const channel = MethodChannel('plugins.flutter.io/url_launcher');
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(channel, (
      call,
    ) async {
      if (call.method == 'launch') {
        launched.add((call.arguments as Map)['url'] as String);
      }
      return true;
    });
    addTearDown(() {
      tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
        channel,
        null,
      );
    });

    const url = 'https://example.com/a%20b';
    await tester.pumpWidget(_wrap(url));
    final paragraph = find.text(url);
    await tester.tapAt(
      tester.getTopLeft(paragraph) +
          Offset(4, tester.getSize(paragraph).height / 2),
    );
    await tester.pumpAndSettle();

    expect(launched, [url]);
  });
}
