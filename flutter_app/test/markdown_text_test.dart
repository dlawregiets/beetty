import 'package:beetty/core/markdown_text.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('plain text passes through unchanged', () {
    expect(
      markdownToPlainText('https://example.com/shared-link'),
      'https://example.com/shared-link',
    );
  });

  test('inline formatting reduces to its text', () {
    expect(markdownToPlainText('**bold** and *italic*'), 'bold and italic');
    expect(markdownToPlainText('`code` here'), 'code here');
    expect(markdownToPlainText('~~struck~~'), 'struck');
  });

  test('links reduce to their visible text', () {
    expect(
      markdownToPlainText('[Beetty](https://example.com) is here'),
      'Beetty is here',
    );
    expect(
      markdownToPlainText('<https://example.com> linked'),
      'https://example.com linked',
    );
  });

  test('headings and blocks collapse to lines', () {
    expect(
      markdownToPlainText('# Title\n\nFirst paragraph.\n\nSecond paragraph.'),
      'Title\nFirst paragraph.\nSecond paragraph.',
    );
  });

  test('lists keep one item per line', () {
    expect(markdownToPlainText('- one\n- two\n- three'), 'one\ntwo\nthree');
  });

  test('code blocks keep their content', () {
    expect(
      markdownToPlainText('```\nmosquitto_pub -t x -m y\n```'),
      'mosquitto_pub -t x -m y',
    );
  });

  test('entities are decoded', () {
    expect(markdownToPlainText('fish &amp; chips'), 'fish & chips');
  });
}
