import 'package:beetty/services/notification_service.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('notification text strips Markdown syntax', () {
    final text = notificationText(
      title: '**Server** down',
      body: 'The **disk** is at *99%*.\n\n- free space\n- reboot',
    );
    expect(text.title, 'Server down');
    expect(text.body, 'The disk is at 99%.\nfree space\nreboot');
  });

  test('plain notification text passes through unchanged', () {
    final text = notificationText(
      title: 'Shared links',
      body: 'https://example.com/shared-link',
    );
    expect(text.title, 'Shared links');
    expect(text.body, 'https://example.com/shared-link');
  });

  test('notification links keep their visible text', () {
    final text = notificationText(
      title: 'Link',
      body: '[Read this](https://example.com/post)',
    );
    expect(text.body, 'Read this');
  });
}
