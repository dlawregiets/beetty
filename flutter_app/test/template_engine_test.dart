import 'dart:convert';

import 'package:beetty/core/template_engine.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  const rawPayload = '''
  {
    "title": "Finished",
    "body": "Done",
    "project": "beetty",
    "durationMs": 48321,
    "timestamp": "2026-11-09T09:19:00Z",
    "detail": {"error": {"message": "overloaded"}, "resources": ["a", "b"]}
  }
  ''';
  final payload = jsonDecode(rawPayload);

  test('renders fields and filters', () {
    expect(
      TemplateEngine.renderSource(
        '{{title}} · {{project}} · {{durationMs | duration}}',
        payload,
      ),
      'Finished · beetty · 48s',
    );
  });

  test('nested paths and join', () {
    expect(
      TemplateEngine.renderSource(
        '{{detail.error.message}} / {{detail.resources | join(", ")}}',
        payload,
      ),
      'overloaded / a, b',
    );
  });

  test('missing fields use default', () {
    expect(
      TemplateEngine.renderSource('{{sessionTitle | default("—")}}', payload),
      '—',
    );
  });

  test('truncate and case filters', () {
    expect(
      TemplateEngine.renderSource('{{title | upper | truncate(3)}}', payload),
      'FIN…',
    );
  });

  test('date filter formats a timestamp', () {
    final instant = DateTime.parse('2026-11-09T09:19:00Z').toLocal();
    final expected =
        '${instant.year}-'
        '${instant.month.toString().padLeft(2, '0')}-'
        '${instant.day.toString().padLeft(2, '0')} '
        '${instant.hour.toString().padLeft(2, '0')}:'
        '${instant.minute.toString().padLeft(2, '0')}';
    expect(
      TemplateEngine.renderSource(
        '{{timestamp | date("yyyy-MM-dd HH:mm")}}',
        payload,
      ),
      expected,
    );
  });

  test('unknown filter is a compile error', () {
    expect(TemplateEngine.compile('{{title | nope}}').errors, isNotEmpty);
  });

  test('unclosed expression is an error', () {
    expect(TemplateEngine.compile('{{title').errors, isNotEmpty);
  });
}
