import 'package:beetty/core/topic_matcher.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('TopicMatcher', () {
    test('exact match', () {
      expect(
        TopicMatcher.matches('opencode/finished', 'opencode/finished'),
        isTrue,
      );
      expect(
        TopicMatcher.matches('opencode/finished', 'opencode/failed'),
        isFalse,
      );
    });

    test('single-level wildcard', () {
      expect(TopicMatcher.matches('opencode/+', 'opencode/finished'), isTrue);
      expect(
        TopicMatcher.matches('opencode/+', 'opencode/finished/extra'),
        isFalse,
      );
      expect(TopicMatcher.matches('+/finished', 'opencode/finished'), isTrue);
    });

    test('multi-level wildcard', () {
      expect(TopicMatcher.matches('opencode/#', 'opencode/finished'), isTrue);
      expect(
        TopicMatcher.matches('opencode/#', 'opencode/finished/extra'),
        isTrue,
      );
      expect(TopicMatcher.matches('opencode/#', 'opencode'), isTrue);
      expect(TopicMatcher.matches('opencode/#', 'other/finished'), isFalse);
    });

    test('system topics are not matched by root wildcard', () {
      expect(TopicMatcher.matches('#', r'$SYS/broker/uptime'), isFalse);
      expect(TopicMatcher.matches(r'$SYS/#', r'$SYS/broker/uptime'), isTrue);
    });

    test('best match prefers the specific filter', () {
      expect(
        TopicMatcher.bestMatch([
          'opencode/#',
          'opencode/finished',
          'opencode/+',
        ], 'opencode/finished'),
        'opencode/finished',
      );
    });
  });
}
