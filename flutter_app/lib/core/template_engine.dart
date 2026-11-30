import 'dart:convert';
import 'dart:math';

import 'json_path.dart';

class TemplateCompileResult {
  const TemplateCompileResult(this.template, this.errors);

  final CompiledTemplate template;
  final List<String> errors;

  bool get isValid => errors.isEmpty;
}

class CompiledTemplate {
  const CompiledTemplate(this.source, this.segments);

  final String source;
  final List<TemplateSegment> segments;
}

sealed class TemplateSegment {
  const TemplateSegment();
}

class LiteralSegment extends TemplateSegment {
  const LiteralSegment(this.text);
  final String text;
}

class ValueSegment extends TemplateSegment {
  const ValueSegment(this.path, this.filters);
  final String path;
  final List<TemplateFilter> filters;
}

class ErrorSegment extends TemplateSegment {
  const ErrorSegment(this.message);
  final String message;
}

class TemplateFilter {
  const TemplateFilter(this.name, this.args);

  final String name;
  final List<FilterArg> args;
}

sealed class FilterArg {
  const FilterArg();
}

class StringArg extends FilterArg {
  const StringArg(this.value);
  final String value;
}

class NumberArg extends FilterArg {
  const NumberArg(this.value);
  final double value;
}

class BoolArg extends FilterArg {
  const BoolArg(this.value);
  final bool value;
}

class NullArg extends FilterArg {
  const NullArg();
}

class TemplateEngine {
  const TemplateEngine._();

  static const _knownFilters = {
    'date',
    'timeago',
    'duration',
    'truncate',
    'default',
    'join',
    'upper',
    'lower',
    'json',
    'number',
  };

  static TemplateCompileResult compile(String source) {
    final segments = <TemplateSegment>[];
    final errors = <String>[];
    var index = 0;
    while (index < source.length) {
      final start = source.indexOf('{{', index);
      if (start < 0) {
        if (index < source.length) {
          segments.add(LiteralSegment(source.substring(index)));
        }
        break;
      }
      if (start > index) {
        segments.add(LiteralSegment(source.substring(index, start)));
      }
      final end = source.indexOf('}}', start + 2);
      if (end < 0) {
        errors.add('Unclosed template expression at position $start');
        segments.add(ErrorSegment('Unclosed expression'));
        break;
      }
      final expression = source.substring(start + 2, end).trim();
      final parsed = _parseExpression(expression);
      if (parsed is ErrorSegment) errors.add(parsed.message);
      segments.add(parsed);
      index = end + 2;
    }
    return TemplateCompileResult(CompiledTemplate(source, segments), errors);
  }

  static String render(CompiledTemplate template, dynamic payload) {
    final out = StringBuffer();
    for (final segment in template.segments) {
      switch (segment) {
        case LiteralSegment():
          out.write(segment.text);
        case ErrorSegment():
          break;
        case ValueSegment():
          dynamic value = JsonPath.get(payload, segment.path);
          for (final filter in segment.filters) {
            value = _applyFilter(value, filter);
          }
          out.write(_display(value));
      }
    }
    return out.toString();
  }

  static String renderSource(String source, dynamic payload) {
    final compiled = compile(source);
    if (compiled.errors.isNotEmpty) return source;
    return render(compiled.template, payload);
  }

  static TemplateSegment _parseExpression(String expression) {
    if (expression.isEmpty) {
      return const ErrorSegment('Empty template expression');
    }
    final parts = _splitFilters(expression);
    if (parts.isEmpty) return const ErrorSegment('Invalid expression');
    final path = parts.first.trim();
    if (path.isEmpty) return const ErrorSegment('Missing field path');
    if (!_isValidPath(path)) {
      return ErrorSegment('Invalid field path: $path');
    }
    final filters = <TemplateFilter>[];
    for (final raw in parts.skip(1)) {
      final filter = _parseFilter(raw.trim());
      if (filter is _FilterParseError) {
        return ErrorSegment(filter.message);
      }
      filters.add(filter as TemplateFilter);
    }
    return ValueSegment(path, filters);
  }

  static dynamic _parseFilter(String raw) {
    if (raw.isEmpty) return const _FilterParseError('Empty filter');
    final open = raw.indexOf('(');
    final String name;
    final String? argText;
    if (open < 0) {
      name = raw.trim();
      argText = null;
    } else {
      if (!raw.endsWith(')')) {
        return _FilterParseError('Unclosed filter arguments: $raw');
      }
      name = raw.substring(0, open).trim();
      argText = raw.substring(open + 1, raw.length - 1);
    }
    if (!_knownFilters.contains(name)) {
      return _FilterParseError('Unknown filter: $name');
    }
    final args = argText == null || argText.trim().isEmpty
        ? const <FilterArg>[]
        : _parseArgs(argText);
    if (args == null) {
      return _FilterParseError('Invalid filter arguments: $raw');
    }
    final valid = switch (name) {
      'truncate' || 'default' => args.length == 1,
      'date' || 'join' || 'number' => args.length <= 1,
      _ => args.isEmpty,
    };
    if (!valid) {
      return _FilterParseError('Wrong number of arguments for filter: $name');
    }
    return TemplateFilter(name, args);
  }

  static List<FilterArg>? _parseArgs(String text) {
    final args = <FilterArg>[];
    var index = 0;
    while (index < text.length) {
      while (index < text.length && text[index].trim().isEmpty) {
        index++;
      }
      if (index >= text.length) break;
      final char = text[index];
      if (char == '"' || char == "'") {
        final quote = char;
        index++;
        final builder = StringBuffer();
        var closed = false;
        while (index < text.length) {
          final current = text[index];
          if (current == '\\' && index + 1 < text.length) {
            builder.write(text[index + 1]);
            index += 2;
            continue;
          }
          if (current == quote) {
            closed = true;
            index++;
            break;
          }
          builder.write(current);
          index++;
        }
        if (!closed) return null;
        args.add(StringArg(builder.toString()));
      } else {
        final start = index;
        while (index < text.length && text[index] != ',') {
          index++;
        }
        final token = text.substring(start, index).trim();
        if (token == 'true') {
          args.add(const BoolArg(true));
        } else if (token == 'false') {
          args.add(const BoolArg(false));
        } else if (token == 'null') {
          args.add(const NullArg());
        } else {
          final number = double.tryParse(token);
          args.add(number != null ? NumberArg(number) : StringArg(token));
        }
      }
      while (index < text.length && text[index].trim().isEmpty) {
        index++;
      }
      if (index < text.length) {
        if (text[index] != ',') return null;
        index++;
      }
    }
    return args;
  }

  static List<String> _splitFilters(String expression) {
    final parts = <String>[];
    final builder = StringBuffer();
    String? quote;
    var escaped = false;
    for (final char in expression.split('')) {
      if (escaped) {
        builder.write(char);
        escaped = false;
        continue;
      }
      if (char == '\\' && quote != null) {
        builder.write(char);
        escaped = true;
        continue;
      }
      if (quote != null) {
        if (char == quote) quote = null;
        builder.write(char);
        continue;
      }
      if (char == '"' || char == "'") {
        quote = char;
        builder.write(char);
      } else if (char == '|') {
        parts.add(builder.toString());
        builder.clear();
      } else {
        builder.write(char);
      }
    }
    parts.add(builder.toString());
    return parts;
  }

  static bool _isValidPath(String path) {
    var index = 0;
    while (index < path.length) {
      final char = path[index];
      if (char == '.') {
        index++;
      } else if (char == '[') {
        final end = path.indexOf(']', index);
        if (end < 0) return false;
        if (int.tryParse(path.substring(index + 1, end).trim()) == null) {
          return false;
        }
        index = end + 1;
      } else {
        final start = index;
        while (index < path.length &&
            path[index] != '.' &&
            path[index] != '[') {
          index++;
        }
        if (start == index) return false;
      }
    }
    return true;
  }

  static dynamic _applyFilter(dynamic value, TemplateFilter filter) {
    switch (filter.name) {
      case 'default':
        if (value == null || _display(value).trim().isEmpty) {
          return _argValue(filter.args.first);
        }
        return value;
      case 'upper':
        return _display(value).toUpperCase();
      case 'lower':
        return _display(value).toLowerCase();
      case 'truncate':
        final max = filter.args.isNotEmpty && filter.args.first is NumberArg
            ? (filter.args.first as NumberArg).value.toInt()
            : 80;
        final text = _display(value);
        return text.length <= max ? text : '${text.substring(0, max)}…';
      case 'join':
        final separator = filter.args.isNotEmpty
            ? _display(_argValue(filter.args.first))
            : ', ';
        if (value is List) {
          return value.map(_display).join(separator);
        }
        return _display(value);
      case 'json':
        if (value == null) return '';
        return jsonEncode(value);
      case 'date':
        final pattern = filter.args.isNotEmpty && filter.args.first is StringArg
            ? (filter.args.first as StringArg).value
            : null;
        return _formatDate(value, pattern);
      case 'timeago':
        return _timeAgo(value);
      case 'duration':
        return _formatDuration(value);
      case 'number':
        final decimals =
            filter.args.isNotEmpty && filter.args.first is NumberArg
            ? (filter.args.first as NumberArg).value.toInt()
            : null;
        return _formatNumber(value, decimals);
      default:
        return value;
    }
  }

  static dynamic _argValue(FilterArg arg) {
    return switch (arg) {
      StringArg() => arg.value,
      NumberArg() => arg.value,
      BoolArg() => arg.value,
      NullArg() => null,
    };
  }

  static String _formatDate(dynamic value, String? pattern) {
    final instant = _parseInstant(value);
    if (instant == null) return _display(value);
    final local = instant.toLocal();
    final format = pattern ?? 'yyyy-MM-dd HH:mm';
    return format
        .replaceAll('yyyy', local.year.toString().padLeft(4, '0'))
        .replaceAll('MM', local.month.toString().padLeft(2, '0'))
        .replaceAll('dd', local.day.toString().padLeft(2, '0'))
        .replaceAll('HH', local.hour.toString().padLeft(2, '0'))
        .replaceAll('mm', local.minute.toString().padLeft(2, '0'))
        .replaceAll('ss', local.second.toString().padLeft(2, '0'))
        .replaceAll('SSS', local.millisecond.toString().padLeft(3, '0'));
  }

  static String _timeAgo(dynamic value) {
    final instant = _parseInstant(value);
    if (instant == null) return _display(value);
    final seconds = DateTime.now().difference(instant).inSeconds;
    if (seconds < 60) return 'just now';
    if (seconds < 3600) return '${seconds ~/ 60}m ago';
    if (seconds < 86400) return '${seconds ~/ 3600}h ago';
    return '${seconds ~/ 86400}d ago';
  }

  static String _formatDuration(dynamic value) {
    final number = _numericValue(value);
    if (number == null) return _display(value);
    final totalSeconds = number.toInt() ~/ 1000;
    if (totalSeconds < 1) return '<1s';
    if (totalSeconds < 60) return '${totalSeconds}s';
    if (totalSeconds < 3600) {
      final minutes = totalSeconds ~/ 60;
      final seconds = totalSeconds % 60;
      return seconds == 0 ? '${minutes}m' : '${minutes}m ${seconds}s';
    }
    final hours = totalSeconds ~/ 3600;
    final minutes = (totalSeconds % 3600) ~/ 60;
    return minutes == 0 ? '${hours}h' : '${hours}h ${minutes}m';
  }

  static String _formatNumber(dynamic value, int? decimals) {
    final number = _numericValue(value);
    if (number == null) return _display(value);
    if (decimals == null) {
      return number % 1 == 0 ? number.toInt().toString() : number.toString();
    }
    if (decimals == 0) return number.round().toString();
    final factor = pow(10, decimals).toDouble();
    final rounded = (number * factor).round() / factor;
    final text = rounded.toString();
    final dot = text.indexOf('.');
    if (dot < 0) return '$text.${List.filled(decimals, '0').join()}';
    final existing = text.length - dot - 1;
    return existing >= decimals
        ? text
        : text + List.filled(decimals - existing, '0').join();
  }

  static DateTime? _parseInstant(dynamic value) {
    if (value is DateTime) return value;
    if (value is num) {
      return DateTime.fromMillisecondsSinceEpoch(value.toInt());
    }
    if (value is String) {
      final parsed = DateTime.tryParse(value);
      if (parsed != null) return parsed;
      final millis = int.tryParse(value);
      if (millis != null) return DateTime.fromMillisecondsSinceEpoch(millis);
    }
    return null;
  }

  static num? _numericValue(dynamic value) {
    if (value is num) return value;
    if (value is String) return num.tryParse(value);
    return null;
  }

  static String _display(dynamic value) {
    if (value == null) return '';
    if (value is String) return value;
    if (value is num || value is bool) return value.toString();
    if (value is Map || value is List) return jsonEncode(value);
    return value.toString();
  }
}

class _FilterParseError {
  const _FilterParseError(this.message);
  final String message;
}
