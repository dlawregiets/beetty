class JsonPath {
  const JsonPath._();

  static dynamic get(dynamic root, String path) {
    final trimmed = path.trim();
    if (trimmed.isEmpty) return root;
    dynamic current = root;
    for (final token in _tokenize(trimmed)) {
      if (token is _Field) {
        if (current is! Map) return null;
        current = current[token.name];
      } else if (token is _Index) {
        if (current is! List) return null;
        if (token.index < 0 || token.index >= current.length) return null;
        current = current[token.index];
      } else {
        return null;
      }
      if (current == null) return null;
    }
    return current;
  }

  static String? getString(dynamic root, String path) {
    final value = get(root, path);
    if (value == null) return null;
    if (value is String) return value;
    if (value is num || value is bool) return value.toString();
    return null;
  }

  static List<_Token> _tokenize(String path) {
    final tokens = <_Token>[];
    var index = 0;
    while (index < path.length) {
      final char = path[index];
      if (char == '.') {
        index++;
      } else if (char == '[') {
        final end = path.indexOf(']', index);
        if (end < 0) return const [];
        final number = int.tryParse(path.substring(index + 1, end).trim());
        if (number == null || number < 0) return const [];
        tokens.add(_Index(number));
        index = end + 1;
      } else {
        final start = index;
        while (index < path.length &&
            path[index] != '.' &&
            path[index] != '[') {
          index++;
        }
        final name = path.substring(start, index);
        if (name.isEmpty) return const [];
        tokens.add(_Field(name));
      }
    }
    return tokens;
  }
}

sealed class _Token {
  const _Token();
}

class _Field extends _Token {
  const _Field(this.name);
  final String name;
}

class _Index extends _Token {
  const _Index(this.index);
  final int index;
}
