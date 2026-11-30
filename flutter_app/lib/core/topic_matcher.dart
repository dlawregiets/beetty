class TopicMatcher {
  const TopicMatcher._();

  static bool matches(String filter, String topic) {
    if (filter == topic) return true;
    if (topic.startsWith(r'$') &&
        (filter.startsWith('#') || filter.startsWith('+'))) {
      return false;
    }

    final filterLevels = filter.split('/');
    final topicLevels = topic.split('/');
    var fi = 0;
    var ti = 0;

    while (fi < filterLevels.length) {
      final level = filterLevels[fi];
      if (level == '#') {
        return fi == filterLevels.length - 1;
      }
      if (ti >= topicLevels.length) {
        return level == '#';
      }
      if (level != '+' && level != topicLevels[ti]) {
        return false;
      }
      fi++;
      ti++;
    }
    return ti == topicLevels.length;
  }

  static String? bestMatch(List<String> filters, String topic) {
    final matching = filters.where((f) => matches(f, topic)).toList();
    if (matching.isEmpty) return null;
    matching.sort((a, b) {
      final length = b.length.compareTo(a.length);
      if (length != 0) return length;
      return _wildcardCount(a).compareTo(_wildcardCount(b));
    });
    return matching.first;
  }

  static int _wildcardCount(String filter) {
    var count = 0;
    for (final codeUnit in filter.codeUnits) {
      if (codeUnit == 43 || codeUnit == 35) count++; // + or #
    }
    return count;
  }
}
