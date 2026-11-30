import 'dart:convert';

import 'package:flutter/material.dart';

// The palette is the TUI's (tui/internal/ui/theme.go), role for role and hex
// for hex. tui/internal/ui/palette_sync_test.go parses these lines, so keep
// each as `const beetty<Role> = Color(0xFFRRGGBB);` on one line.
//
// Values follow the bee mascot: navy outline, honey and orange, pale sky-blue
// wings, teal and cream. Role names such as Pink/Lavender are retained for the
// shared widget API; read them as accent slots.

// On the terminal background.
const beettyText = Color(0xFFFFFDF5);
const beettyMuted = Color(0xFFA7B7BE);
const beettySubtle = Color(0xFF3A4F59); // hairlines and separators
const beettyBorder = Color(0xFFFFB13B); // honey rules and dialog borders
const beettyPink = Color(0xFFFFB13B);
const beettySpecial = Color(0xFF58B0A3); // teal: links, ticks, notify
const beettyCyan = Color(0xFF9ADCEF);
const beettyYellow = Color(0xFFFFCA3A);
const beettyOrange = Color(0xFFF7941D);
const beettyLavender = Color(0xFFCBEFF7);
const beettyError = Color(0xFFFF7A6B);
const beettyCode = Color(0xFF20343D); // background of inline code

// Navy-teal cards: panels and the selected message.
const beettyCard = Color(0xFF244653);
const beettyCardText = Color(0xFFFFFDF5);
const beettyCardMuted = Color(0xFFC2D6DC);
const beettyCardFocus = Color(0xFFFFCA3A); // section labels, focused field
const beettyCardKey = Color(0xFF9ADCEF); // accents and keys on a card
const beettyCardError = Color(0xFFFFC2B8);

// Console: text fields and logs, a dark inset set apart from the cards.
const beettyConsole = Color(0xFF1B2C34);
const beettyConsoleText = Color(0xFFD7E7EC);

// Choice chips, like the Lip Gloss example's Yes / Maybe buttons.
const beettyChip = Color(0xFF3A5360);
const beettyChipText = Color(0xFFFFF3D6);

// Status bar and its coloured segments. Nugget is navy text on bright honey,
// sky and teal segments.
const beettyBar = Color(0xFF24343C);
const beettyBarText = Color(0xFFC3D4DA);
const beettyNugget = Color(0xFF1E3542); // text on the coloured segments
const beettyHot = Color(0xFFFFCA3A); // the logo and the screen name
const beettyViolet = Color(0xFF9ADCEF);
const beettyIndigo = Color(0xFF58B0A3);

// Flutter only: the TUI draws on the terminal's own background, the app
// paints the one the contrast rules assume.
const beettyBackground = Color(0xFF14232B);

/// The bundled JetBrainsMono Nerd Font Mono.
const beettyFontFamily = 'BeettyMono';

/// Surfaces are square, like terminal cells.
const beettySquare = RoundedRectangleBorder();

/// Text colours for the surface a widget sits on: the terminal background or
/// a navy-teal card. Shared widgets read it so they stay legible on both.
@immutable
class BeettyInk extends ThemeExtension<BeettyInk> {
  const BeettyInk({
    required this.text,
    required this.muted,
    required this.label,
    required this.accent,
    required this.error,
  });

  final Color text;
  final Color muted;

  /// Section labels: honey on the terminal, yellow on a card.
  final Color label;

  /// Links, ticks and keys.
  final Color accent;
  final Color error;

  static const terminal = BeettyInk(
    text: beettyText,
    muted: beettyMuted,
    label: beettyPink,
    accent: beettySpecial,
    error: beettyError,
  );

  static const card = BeettyInk(
    text: beettyCardText,
    muted: beettyCardMuted,
    label: beettyCardFocus,
    accent: beettyCardKey,
    error: beettyCardError,
  );

  static BeettyInk of(BuildContext context) =>
      Theme.of(context).extension<BeettyInk>() ?? terminal;

  @override
  BeettyInk copyWith({
    Color? text,
    Color? muted,
    Color? label,
    Color? accent,
    Color? error,
  }) {
    return BeettyInk(
      text: text ?? this.text,
      muted: muted ?? this.muted,
      label: label ?? this.label,
      accent: accent ?? this.accent,
      error: error ?? this.error,
    );
  }

  @override
  BeettyInk lerp(covariant BeettyInk? other, double t) {
    if (other == null) return this;
    return t < 0.5 ? this : other;
  }
}

ThemeData buildBeettyTheme() {
  const scheme = ColorScheme.dark(
    primary: beettyPink,
    onPrimary: beettyBackground,
    primaryContainer: beettyCard,
    onPrimaryContainer: beettyCardText,
    secondary: beettyCyan,
    onSecondary: beettyBackground,
    secondaryContainer: beettyChip,
    onSecondaryContainer: beettyChipText,
    tertiary: beettyYellow,
    onTertiary: beettyBackground,
    surface: beettyBackground,
    onSurface: beettyText,
    surfaceDim: beettyBackground,
    surfaceBright: beettyCode,
    surfaceContainerLowest: beettyBackground,
    surfaceContainerLow: beettyBackground,
    surfaceContainer: beettyCode,
    surfaceContainerHigh: beettyCode,
    surfaceContainerHighest: beettyCode,
    onSurfaceVariant: beettyMuted,
    outline: beettySubtle,
    outlineVariant: beettySubtle,
    error: beettyError,
    onError: beettyBackground,
    inverseSurface: beettyBar,
    onInverseSurface: beettyBarText,
    inversePrimary: beettyYellow,
    shadow: Colors.transparent,
    scrim: Colors.black54,
    surfaceTint: Colors.transparent,
  );

  final base = ThemeData(
    useMaterial3: true,
    brightness: Brightness.dark,
    colorScheme: scheme,
    fontFamily: beettyFontFamily,
    scaffoldBackgroundColor: beettyBackground,
    canvasColor: beettyBackground,
  );

  final textTheme = base.textTheme
      .apply(
        bodyColor: beettyText,
        displayColor: beettyText,
        fontFamily: beettyFontFamily,
      )
      .copyWith(
        titleLarge: base.textTheme.titleLarge!.copyWith(
          fontFamily: beettyFontFamily,
          fontSize: 19,
          fontWeight: FontWeight.bold,
          color: beettyText,
        ),
        headlineSmall: base.textTheme.headlineSmall!.copyWith(
          fontFamily: beettyFontFamily,
          fontSize: 21,
          fontWeight: FontWeight.bold,
          color: beettyText,
        ),
        labelSmall: base.textTheme.labelSmall!.copyWith(
          fontFamily: beettyFontFamily,
          fontWeight: FontWeight.normal,
          fontSize: 11,
          letterSpacing: 0.2,
          color: beettyMuted,
        ),
        labelMedium: base.textTheme.labelMedium!.copyWith(
          fontFamily: beettyFontFamily,
          fontWeight: FontWeight.normal,
          fontSize: 12,
          letterSpacing: 0.2,
          color: beettyMuted,
        ),
        labelLarge: base.textTheme.labelLarge!.copyWith(
          fontFamily: beettyFontFamily,
          fontWeight: FontWeight.bold,
          fontSize: 13,
          letterSpacing: 0.2,
          color: beettyText,
        ),
      );

  final buttonText = textTheme.labelLarge!.copyWith(
    fontWeight: FontWeight.bold,
  );

  return base.copyWith(
    textTheme: textTheme,
    primaryTextTheme: textTheme,
    dividerColor: beettySubtle,
    dividerTheme: const DividerThemeData(
      color: beettySubtle,
      thickness: 1,
      space: 1,
    ),
    appBarTheme: AppBarTheme(
      backgroundColor: beettyBackground,
      surfaceTintColor: Colors.transparent,
      foregroundColor: beettyText,
      elevation: 0,
      scrolledUnderElevation: 0,
      centerTitle: false,
      titleTextStyle: textTheme.titleMedium!.copyWith(
        fontWeight: FontWeight.bold,
        color: beettyText,
      ),
    ),
    // Primary actions use the honey segment.
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: beettyHot,
        foregroundColor: beettyNugget,
        disabledBackgroundColor: beettySubtle,
        disabledForegroundColor: beettyMuted,
        elevation: 0,
        textStyle: buttonText,
        shape: beettySquare,
      ),
    ),
    // Secondary actions are its "Maybe": a grey chip.
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        backgroundColor: beettyChip,
        foregroundColor: beettyChipText,
        disabledBackgroundColor: beettyChip.withValues(alpha: 0.45),
        disabledForegroundColor: beettyChipText.withValues(alpha: 0.55),
        side: BorderSide.none,
        elevation: 0,
        textStyle: buttonText,
        shape: beettySquare,
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        foregroundColor: beettyPink,
        textStyle: buttonText,
        shape: beettySquare,
      ),
    ),
    elevatedButtonTheme: ElevatedButtonThemeData(
      style: ElevatedButton.styleFrom(
        backgroundColor: beettyChip,
        foregroundColor: beettyChipText,
        elevation: 0,
        shape: beettySquare,
      ),
    ),
    iconButtonTheme: IconButtonThemeData(
      style: IconButton.styleFrom(foregroundColor: beettyText),
    ),
    iconTheme: const IconThemeData(color: beettyText),
    // Text fields are a dark console inset with a yellow focus line.
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: beettyConsole,
      isDense: true,
      contentPadding: const EdgeInsets.fromLTRB(12, 10, 12, 10),
      labelStyle: const TextStyle(color: beettyCardMuted),
      floatingLabelStyle: WidgetStateTextStyle.resolveWith((states) {
        if (states.contains(WidgetState.error)) {
          return const TextStyle(color: beettyCardError);
        }
        if (states.contains(WidgetState.focused)) {
          return const TextStyle(color: beettyCardFocus);
        }
        return const TextStyle(color: beettyCardMuted);
      }),
      helperStyle: textTheme.bodySmall!.copyWith(color: beettyCardMuted),
      helperMaxLines: 3,
      errorMaxLines: 3,
      hintStyle: const TextStyle(color: beettyMuted),
      errorStyle: textTheme.bodySmall!.copyWith(color: beettyCardError),
      prefixIconColor: beettyConsoleText,
      suffixIconColor: beettyConsoleText,
      border: const UnderlineInputBorder(
        borderRadius: BorderRadius.zero,
        borderSide: BorderSide.none,
      ),
      enabledBorder: const UnderlineInputBorder(
        borderRadius: BorderRadius.zero,
        borderSide: BorderSide.none,
      ),
      disabledBorder: const UnderlineInputBorder(
        borderRadius: BorderRadius.zero,
        borderSide: BorderSide.none,
      ),
      focusedBorder: const UnderlineInputBorder(
        borderRadius: BorderRadius.zero,
        borderSide: BorderSide(color: beettyCardFocus, width: 2),
      ),
      errorBorder: const UnderlineInputBorder(
        borderRadius: BorderRadius.zero,
        borderSide: BorderSide(color: beettyCardError),
      ),
      focusedErrorBorder: const UnderlineInputBorder(
        borderRadius: BorderRadius.zero,
        borderSide: BorderSide(color: beettyCardError, width: 2),
      ),
    ),
    textSelectionTheme: TextSelectionThemeData(
      cursorColor: beettyCardFocus,
      selectionColor: beettyBorder.withValues(alpha: 0.55),
      selectionHandleColor: beettyPink,
    ),
    switchTheme: SwitchThemeData(
      thumbColor: WidgetStateProperty.resolveWith(
        (states) => states.contains(WidgetState.selected)
            ? beettyBackground
            : beettyMuted,
      ),
      trackColor: WidgetStateProperty.resolveWith(
        (states) =>
            states.contains(WidgetState.selected) ? beettySpecial : beettyCode,
      ),
      trackOutlineColor: WidgetStateProperty.resolveWith(
        (states) => states.contains(WidgetState.selected)
            ? Colors.transparent
            : beettyMuted,
      ),
    ),
    checkboxTheme: CheckboxThemeData(
      fillColor: WidgetStateProperty.resolveWith(
        (states) => states.contains(WidgetState.selected)
            ? beettySpecial
            : Colors.transparent,
      ),
      checkColor: const WidgetStatePropertyAll(beettyBackground),
      shape: beettySquare,
    ),
    progressIndicatorTheme: const ProgressIndicatorThemeData(
      color: beettyPink,
      linearTrackColor: beettySubtle,
      circularTrackColor: beettySubtle,
    ),
    chipTheme: base.chipTheme.copyWith(
      color: WidgetStateProperty.resolveWith(beettyChipColor),
      side: BorderSide.none,
      shape: beettySquare,
      showCheckmark: false,
      elevation: 0,
      pressElevation: 0,
      labelStyle: buttonText.copyWith(
        color: WidgetStateColor.resolveWith(
          (states) => states.contains(WidgetState.selected)
              ? beettyNugget
              : beettyChipText,
        ),
      ),
    ),
    // Dialogs are outlined in honey on the terminal background.
    dialogTheme: DialogThemeData(
      backgroundColor: beettyBackground,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      shape: const RoundedRectangleBorder(
        side: BorderSide(color: beettyBorder),
      ),
      titleTextStyle: textTheme.titleMedium!.copyWith(
        color: beettyPink,
        fontWeight: FontWeight.bold,
      ),
      contentTextStyle: textTheme.bodyMedium!.copyWith(color: beettyText),
    ),
    // Snackbars borrow the status bar's colours.
    snackBarTheme: SnackBarThemeData(
      backgroundColor: beettyBar,
      contentTextStyle: textTheme.bodyMedium!.copyWith(color: beettyBarText),
      actionTextColor: beettyYellow,
      elevation: 0,
      shape: beettySquare,
    ),
    popupMenuTheme: PopupMenuThemeData(
      color: beettyConsole,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      shape: const RoundedRectangleBorder(
        side: BorderSide(color: beettyBorder),
      ),
      textStyle: textTheme.bodyMedium!.copyWith(color: beettyConsoleText),
    ),
    tooltipTheme: TooltipThemeData(
      decoration: const BoxDecoration(color: beettyBar),
      textStyle: textTheme.bodySmall!.copyWith(color: beettyBarText),
    ),
    listTileTheme: const ListTileThemeData(
      iconColor: beettyMuted,
      textColor: beettyText,
    ),
    extensions: const [BeettyInk.terminal],
  );
}

/// Chip fill: a hot segment when selected, a grey chip otherwise.
Color beettyChipColor(Set<WidgetState> states) {
  if (states.contains(WidgetState.selected)) return beettyHot;
  if (states.contains(WidgetState.disabled)) {
    return beettyChip.withValues(alpha: 0.45);
  }
  return beettyChip;
}

final _cardThemes = Expando<ThemeData>('beettyCardTheme');

/// The theme inside a navy-teal card: cream text, pale blue help text, yellow
/// labels, mint accents and console-coloured fields.
ThemeData beettyCardTheme(ThemeData outer) {
  return _cardThemes[outer] ??= _buildCardTheme(outer);
}

ThemeData _buildCardTheme(ThemeData outer) {
  final textTheme = outer.textTheme
      .apply(bodyColor: beettyCardText, displayColor: beettyCardText)
      .copyWith(
        labelSmall: outer.textTheme.labelSmall!.copyWith(
          color: beettyCardMuted,
        ),
        labelMedium: outer.textTheme.labelMedium!.copyWith(
          color: beettyCardMuted,
        ),
        labelLarge: outer.textTheme.labelLarge!.copyWith(color: beettyCardText),
      );
  return outer.copyWith(
    textTheme: textTheme,
    // Field text uses onSurface: console text on the console inset.
    colorScheme: outer.colorScheme.copyWith(
      onSurface: beettyConsoleText,
      onSurfaceVariant: beettyCardMuted,
    ),
    dividerColor: beettyCardMuted.withValues(alpha: 0.4),
    iconTheme: const IconThemeData(color: beettyCardText),
    listTileTheme: ListTileThemeData(
      iconColor: beettyCardMuted,
      textColor: beettyCardText,
      titleTextStyle: textTheme.bodyLarge!.copyWith(color: beettyCardText),
      subtitleTextStyle: textTheme.bodyMedium!.copyWith(color: beettyCardMuted),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        foregroundColor: beettyCardKey,
        disabledForegroundColor: beettyCardMuted.withValues(alpha: 0.5),
        textStyle: textTheme.labelLarge,
        shape: beettySquare,
      ),
    ),
    iconButtonTheme: IconButtonThemeData(
      style: IconButton.styleFrom(foregroundColor: beettyCardText),
    ),
    switchTheme: SwitchThemeData(
      thumbColor: WidgetStateProperty.resolveWith(
        (states) => states.contains(WidgetState.selected)
            ? beettyConsole
            : beettyCardMuted,
      ),
      trackColor: WidgetStateProperty.resolveWith(
        (states) => states.contains(WidgetState.selected)
            ? beettyCardKey
            : beettyConsole,
      ),
      trackOutlineColor: WidgetStateProperty.resolveWith(
        (states) => states.contains(WidgetState.selected)
            ? Colors.transparent
            : beettyCardMuted,
      ),
    ),
    extensions: const [BeettyInk.card],
  );
}

/// A topic's accent, exactly as the TUI's topicColor: well-known prefixes
/// get fixed colours and the rest hash (FNV-1a, 32 bit) into the palette.
Color topicColor(String topic) {
  if (topic.startsWith('opencode')) return beettyPink;
  if (topic.startsWith('beetty/share')) return beettyCyan;
  if (topic.startsWith('home/')) return beettySpecial;
  const palette = [
    beettyPink,
    beettyCyan,
    beettySpecial,
    beettyYellow,
    beettyLavender,
    beettyOrange,
  ];
  return palette[fnv1a32(utf8.encode(topic)) % palette.length];
}

/// 32-bit FNV-1a. The multiply by the prime (0x01000193) is split into
/// `hash * 0x193 + hash << 24` so it stays exact in JavaScript numbers.
int fnv1a32(List<int> bytes) {
  var hash = 0x811c9dc5;
  for (final byte in bytes) {
    hash = (hash ^ byte) & 0xFFFFFFFF;
    hash = (hash * 0x193 + ((hash << 24) & 0xFFFFFFFF)) & 0xFFFFFFFF;
  }
  return hash;
}
