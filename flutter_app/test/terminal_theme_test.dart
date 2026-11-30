import 'dart:math' as math;

import 'package:beetty/theme/beetty_theme.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

/// WCAG relative luminance, the same formula as the TUI's theme_test.go.
double _luminance(Color color) {
  final argb = color.toARGB32();
  double channel(int shift) {
    final c = ((argb >> shift) & 0xFF) / 255;
    if (c <= 0.03928) return c / 12.92;
    return math.pow((c + 0.055) / 1.055, 2.4).toDouble();
  }

  return 0.2126 * channel(16) + 0.7152 * channel(8) + 0.0722 * channel(0);
}

double _contrast(Color a, Color b) {
  var la = _luminance(a);
  var lb = _luminance(b);
  if (la < lb) (la, lb) = (lb, la);
  return (la + 0.05) / (lb + 0.05);
}

void main() {
  test('palette matches the TUI palette roles exactly', () {
    const expected = <String, (Color, int)>{
      'beettyText': (beettyText, 0xFFFFFDF5),
      'beettyMuted': (beettyMuted, 0xFFA7B7BE),
      'beettySubtle': (beettySubtle, 0xFF3A4F59),
      'beettyBorder': (beettyBorder, 0xFFFFB13B),
      'beettyPink': (beettyPink, 0xFFFFB13B),
      'beettySpecial': (beettySpecial, 0xFF58B0A3),
      'beettyCyan': (beettyCyan, 0xFF9ADCEF),
      'beettyYellow': (beettyYellow, 0xFFFFCA3A),
      'beettyOrange': (beettyOrange, 0xFFF7941D),
      'beettyLavender': (beettyLavender, 0xFFCBEFF7),
      'beettyError': (beettyError, 0xFFFF7A6B),
      'beettyCode': (beettyCode, 0xFF20343D),
      'beettyCard': (beettyCard, 0xFF244653),
      'beettyCardText': (beettyCardText, 0xFFFFFDF5),
      'beettyCardMuted': (beettyCardMuted, 0xFFC2D6DC),
      'beettyCardFocus': (beettyCardFocus, 0xFFFFCA3A),
      'beettyCardKey': (beettyCardKey, 0xFF9ADCEF),
      'beettyCardError': (beettyCardError, 0xFFFFC2B8),
      'beettyConsole': (beettyConsole, 0xFF1B2C34),
      'beettyConsoleText': (beettyConsoleText, 0xFFD7E7EC),
      'beettyChip': (beettyChip, 0xFF3A5360),
      'beettyChipText': (beettyChipText, 0xFFFFF3D6),
      'beettyBar': (beettyBar, 0xFF24343C),
      'beettyBarText': (beettyBarText, 0xFFC3D4DA),
      'beettyNugget': (beettyNugget, 0xFF1E3542),
      'beettyHot': (beettyHot, 0xFFFFCA3A),
      'beettyViolet': (beettyViolet, 0xFF9ADCEF),
      'beettyIndigo': (beettyIndigo, 0xFF58B0A3),
      'beettyBackground': (beettyBackground, 0xFF14232B),
    };
    for (final entry in expected.entries) {
      final (color, value) = entry.value;
      expect(
        color.toARGB32(),
        value,
        reason: '${entry.key} should be 0x${value.toRadixString(16)}',
      );
    }
  });

  test('the theme uses the bundled Nerd Font everywhere', () {
    final theme = buildBeettyTheme();
    final styles = [
      theme.textTheme.bodySmall,
      theme.textTheme.bodyMedium,
      theme.textTheme.bodyLarge,
      theme.textTheme.titleMedium,
      theme.textTheme.titleLarge,
      theme.textTheme.labelSmall,
      theme.textTheme.labelMedium,
      theme.textTheme.labelLarge,
      theme.textTheme.headlineSmall,
    ];
    for (final style in styles) {
      expect(style?.fontFamily, 'BeettyMono');
    }
    expect(theme.scaffoldBackgroundColor, beettyBackground);
  });

  group('topicColor matches the TUI', () {
    test('well-known prefixes get fixed colours', () {
      expect(topicColor('opencode/session'), beettyPink);
      expect(topicColor('opencode'), beettyPink);
      expect(topicColor('beetty/share'), beettyCyan);
      expect(topicColor('beetty/share/links'), beettyCyan);
      expect(topicColor('home/door'), beettySpecial);
    });

    test('other topics hash with FNV-1a into the accent palette', () {
      expect(topicColor('alerts'), beettyPink);
      expect(topicColor('sensors/temp'), beettyOrange);
      expect(topicColor('beetty/other'), beettyOrange);
      expect(topicColor('deploys'), beettyOrange);
      expect(topicColor('x'), beettyYellow);
    });
  });

  test('text keeps the TUI contrast rules', () {
    final checks = <(String, Color, Color, double)>[
      ('card text', beettyCardText, beettyCard, 4.5),
      ('card muted', beettyCardMuted, beettyCard, 4.5),
      ('card focus', beettyCardFocus, beettyCard, 4.5),
      ('card key', beettyCardKey, beettyCard, 4.5),
      ('card error', beettyCardError, beettyCard, 4.5),
      ('bar text', beettyBarText, beettyBar, 4.5),
      ('bar accent', beettyYellow, beettyBar, 4.5),
      ('console text', beettyConsoleText, beettyConsole, 4.5),
      ('console hint', beettyMuted, beettyConsole, 4.5),
      ('chip text', beettyChipText, beettyChip, 4.5),
      ('hot segment', beettyNugget, beettyHot, 3),
      ('violet segment', beettyNugget, beettyViolet, 3),
      ('indigo segment', beettyNugget, beettyIndigo, 3),
      ('text', beettyText, beettyBackground, 4.5),
      ('muted', beettyMuted, beettyBackground, 4.5),
      ('error', beettyError, beettyBackground, 4.5),
      for (final color in [
        beettyPink,
        beettyCyan,
        beettySpecial,
        beettyYellow,
        beettyLavender,
        beettyOrange,
      ])
        (
          'topic ${color.toARGB32().toRadixString(16)}',
          color,
          beettyBackground,
          4.5,
        ),
    ];
    for (final (name, fg, bg, min) in checks) {
      final ratio = _contrast(fg, bg);
      expect(
        ratio,
        greaterThanOrEqualTo(min),
        reason: '$name: contrast ${ratio.toStringAsFixed(2)} < $min',
      );
    }
  });
}
