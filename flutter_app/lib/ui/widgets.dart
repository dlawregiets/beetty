import 'dart:async';

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../core/formatting.dart';
import '../theme/beetty_theme.dart';

/// The bee mascot. Decorative, so screen readers skip it.
class BeettyLogo extends StatelessWidget {
  const BeettyLogo({super.key, this.size = 38});

  final double size;

  @override
  Widget build(BuildContext context) {
    return Image.asset(
      'assets/images/beetty_logo.png',
      width: size,
      height: size,
      fit: BoxFit.contain,
      filterQuality: FilterQuality.high,
      excludeFromSemantics: true,
    );
  }
}

/// The Beetty wordmark, with the pink full stop from the mockups.
class BeettyWordmark extends StatelessWidget {
  const BeettyWordmark({super.key, this.fontSize});

  final double? fontSize;

  @override
  Widget build(BuildContext context) {
    final style = Theme.of(context).textTheme.titleLarge?.copyWith(
      color: beettyText,
      fontWeight: FontWeight.bold,
      letterSpacing: -0.5,
      fontSize: fontSize,
    );
    return Text.rich(
      TextSpan(
        children: [
          const TextSpan(text: 'Beetty'),
          TextSpan(text: '.', style: TextStyle(color: beettyPink)),
        ],
      ),
      style: style,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
    );
  }
}

/// The app name and version with the mascot beside it, for the about line.
class BeettyVersionBadge extends StatelessWidget {
  const BeettyVersionBadge({super.key, required this.text});

  final String text;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        const BeettyLogo(size: 28),
        const SizedBox(width: 8),
        Text(
          text,
          style: Theme.of(context).textTheme.bodySmall
              ?.copyWith(color: beettyMuted),
        ),
      ],
    );
  }
}

/// A small solid tag, such as INVALID, in dark text on a bright colour.
class StatusPill extends StatelessWidget {
  const StatusPill({super.key, required this.text, required this.color});

  final String text;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
      color: color,
      child: Text(
        text,
        style: Theme.of(context).textTheme.labelSmall
            ?.copyWith(color: beettyBackground, fontWeight: FontWeight.bold),
      ),
    );
  }
}

/// A coloured status-bar segment, like the TUI's "beetty" and "vdev" labels.
class BeettyNugget extends StatelessWidget {
  const BeettyNugget({super.key, required this.text, required this.color});

  final String text;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      color: color,
      child: Text(
        text,
        maxLines: 1,
        style: Theme.of(context).textTheme.labelLarge
            ?.copyWith(color: beettyNugget, fontWeight: FontWeight.bold),
      ),
    );
  }
}

/// The 1 px purple rule under the header.
class BeettyHeaderRule extends StatelessWidget implements PreferredSizeWidget {
  const BeettyHeaderRule({super.key});

  @override
  Size get preferredSize => const Size.fromHeight(1);

  @override
  Widget build(BuildContext context) => Container(height: 1, color: beettyBorder);
}

/// The app bar of a sub-screen: a back arrow, the pink "beetty" segment and
/// the screen title, over the purple rule.
AppBar beettySubAppBar(
  BuildContext context, {
  required String title,
  required VoidCallback onBack,
  List<Widget>? actions,
}) {
  return AppBar(
    toolbarHeight: appBarHeight(context, 56),
    titleSpacing: 4,
    leading: IconButton(
      onPressed: onBack,
      icon: const Icon(Icons.arrow_back),
      tooltip: 'Back',
    ),
    title: Row(
      children: [
        const BeettyNugget(text: 'beetty', color: beettyHot),
        const SizedBox(width: 12),
        Flexible(
          child: Text(title, maxLines: 1, overflow: TextOverflow.ellipsis),
        ),
      ],
    ),
    actions: actions,
    bottom: const BeettyHeaderRule(),
  );
}

/// The status bar along the bottom, like the TUI footer: the screen name in a
/// hot segment, status text, then the clock and the message count.
class BeettyStatusBar extends StatelessWidget {
  const BeettyStatusBar({
    super.key,
    required this.mode,
    required this.info,
    required this.count,
  });

  final String mode;
  final String info;
  final int count;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      container: true,
      label: '$mode. $info',
      excludeSemantics: true,
      child: Container(
        color: beettyBar,
        child: Row(
          children: [
            BeettyNugget(text: mode, color: beettyHot),
            const SizedBox(width: 8),
            Expanded(
              child: Text(
                info,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.labelLarge?.copyWith(
                  color: beettyBarText,
                  fontWeight: FontWeight.normal,
                ),
              ),
            ),
            const SizedBox(width: 8),
            const _BeettyClock(),
            // U+F0E0 is the Nerd Font envelope glyph.
            BeettyNugget(text: '\u{f0e0} $count', color: beettyIndigo),
          ],
        ),
      ),
    );
  }
}

class _BeettyClock extends StatefulWidget {
  const _BeettyClock();

  @override
  State<_BeettyClock> createState() => _BeettyClockState();
}

class _BeettyClockState extends State<_BeettyClock> {
  Timer? _timer;

  @override
  void initState() {
    super.initState();
    _schedule();
  }

  /// Ticks on the next minute boundary rather than polling.
  void _schedule() {
    final now = DateTime.now();
    final next = Duration(
      seconds: 60 - now.second,
      milliseconds: -now.millisecond,
    );
    _timer = Timer(next, () {
      if (!mounted) return;
      setState(() {});
      _schedule();
    });
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return BeettyNugget(text: formatTime(DateTime.now()), color: beettyViolet);
  }
}

/// A solid purple panel, like the TUI's cards. Everything inside picks up the
/// card theme: white text, lavender help, yellow labels, console fields.
class SectionCard extends StatelessWidget {
  const SectionCard({super.key, required this.child, this.padding = 16});

  final Widget child;
  final double padding;

  @override
  Widget build(BuildContext context) {
    final theme = beettyCardTheme(Theme.of(context));
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Material(
        color: beettyCard,
        child: Theme(
          data: theme,
          child: DefaultTextStyle.merge(
            style: const TextStyle(color: beettyCardText),
            child: Padding(
              padding: EdgeInsets.all(padding),
              child: SizedBox(width: double.infinity, child: child),
            ),
          ),
        ),
      ),
    );
  }
}

/// An uppercase bold section label: yellow on a card, pink on the terminal.
class SectionLabel extends StatelessWidget {
  const SectionLabel(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      header: true,
      child: Text(
        text.toUpperCase(),
        style: Theme.of(context).textTheme.labelLarge?.copyWith(
          color: BeettyInk.of(context).label,
          fontWeight: FontWeight.bold,
        ),
      ),
    );
  }
}

/// A choice chip in the TUI's style: the selected one is a hot segment with
/// bold underlined text, the others grey chips.
class BeettyChip extends StatelessWidget {
  const BeettyChip({
    super.key,
    required this.label,
    required this.selected,
    required this.onSelected,
    this.unread = false,
  });

  final String label;
  final bool selected;
  final ValueChanged<bool>? onSelected;

  /// Draws a small dot before the label: messages arrived here unseen.
  final bool unread;

  @override
  Widget build(BuildContext context) {
    final textStyle = Theme.of(context).textTheme.labelLarge?.copyWith(
      color: selected ? beettyNugget : beettyChipText,
      fontWeight: selected ? FontWeight.bold : FontWeight.normal,
      decoration: selected ? TextDecoration.underline : null,
      decorationColor: beettyNugget,
    );
    return ChoiceChip(
      label: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (unread) ...[
            Icon(
              Icons.circle,
              size: 6,
              color: selected ? beettyNugget : beettyPink,
              semanticLabel: 'Unread',
            ),
            const SizedBox(width: 5),
          ],
          Text(label, style: textStyle),
        ],
      ),
      selected: selected,
      onSelected: onSelected,
      showCheckmark: false,
      color: const WidgetStateProperty.fromMap({
        WidgetState.selected: beettyHot,
        WidgetState.disabled: beettySubtle,
        WidgetState.any: beettyChip,
      }),
      side: BorderSide.none,
      shape: beettySquare,
    );
  }
}

/// SnackBar with an Undo action that still auto-dismisses.
///
/// Flutter defaults `persist` to `action != null`, so a snackbar carrying an
/// action would otherwise stay on screen forever regardless of `duration`.
SnackBar undoSnackBar({
  required String message,
  required VoidCallback onUndo,
  Duration duration = const Duration(seconds: 5),
}) {
  return SnackBar(
    content: Text(message),
    duration: duration,
    persist: false,
    action: SnackBarAction(label: 'Undo', onPressed: onUndo),
  );
}

/// AppBar height that still fits two stacked text lines at large font scales.
double appBarHeight(BuildContext context, double base) {
  final scaled = MediaQuery.textScalerOf(context).scale(48) + 16;
  return scaled > base ? scaled : base;
}

/// A centred notice in a purple outline, like the TUI's empty-feed dialog.
class EmptyState extends StatelessWidget {
  const EmptyState({
    super.key,
    required this.title,
    required this.body,
    this.button,
    this.onPressed,
  });

  final String title;
  final String body;
  final String? button;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    return Center(
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(16),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 420),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const BeettyLogo(size: 96),
              const SizedBox(height: 12),
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 24,
                  vertical: 20,
                ),
                decoration: BoxDecoration(
                  border: Border.all(color: beettyBorder),
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      title,
                      textAlign: TextAlign.center,
                      style: textTheme.titleMedium?.copyWith(
                        color: beettyPink,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                    const SizedBox(height: 10),
                    Text(
                      body,
                      textAlign: TextAlign.center,
                      style: textTheme.bodyMedium?.copyWith(color: beettyMuted),
                    ),
                    if (button != null && onPressed != null) ...[
                      const SizedBox(height: 16),
                      FilledButton(onPressed: onPressed, child: Text(button!)),
                    ],
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class ErrorBanner extends StatelessWidget {
  const ErrorBanner({super.key, required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      margin: const EdgeInsets.fromLTRB(12, 6, 12, 6),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(border: Border.all(color: beettyError)),
      child: Text(
        message,
        style: Theme.of(context).textTheme.bodySmall
            ?.copyWith(color: beettyError),
      ),
    );
  }
}

/// A labelled value on one line, like the TUI's `TOPIC  home/door`.
class MetaCell extends StatelessWidget {
  const MetaCell({super.key, required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final ink = BeettyInk.of(context);
    final textTheme = Theme.of(context).textTheme;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label,
          style: textTheme.bodyMedium?.copyWith(
            color: ink.label,
            fontWeight: FontWeight.bold,
          ),
        ),
        const SizedBox(width: 16),
        Expanded(
          child: SelectableText(
            value,
            style: textTheme.bodyMedium?.copyWith(color: ink.muted),
          ),
        ),
      ],
    );
  }
}

class LinkText extends StatefulWidget {
  const LinkText({
    super.key,
    required this.text,
    this.style,
    this.maxLines,
    this.overflow = TextOverflow.clip,
  });

  final String text;
  final TextStyle? style;
  final int? maxLines;
  final TextOverflow overflow;

  @override
  State<LinkText> createState() => _LinkTextState();
}

class _LinkTextState extends State<LinkText> {
  final _recognizers = <TapGestureRecognizer>[];
  static final _urlPattern = RegExp(r'https?://[^\s<>"()]+');

  @override
  void dispose() {
    for (final recognizer in _recognizers) {
      recognizer.dispose();
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    for (final recognizer in _recognizers) {
      recognizer.dispose();
    }
    _recognizers.clear();
    final style =
        widget.style ??
        Theme.of(context).textTheme.bodyMedium
            ?.copyWith(color: BeettyInk.of(context).muted);
    final spans = <InlineSpan>[];
    var index = 0;
    for (final match in _urlPattern.allMatches(widget.text)) {
      if (match.start > index) {
        spans.add(TextSpan(text: widget.text.substring(index, match.start)));
      }
      final url = match.group(0)!;
      final recognizer = TapGestureRecognizer()..onTap = () => _open(url);
      _recognizers.add(recognizer);
      spans.add(
        TextSpan(
          text: url,
          style: TextStyle(
            color: BeettyInk.of(context).accent,
            decoration: TextDecoration.underline,
            decorationColor: BeettyInk.of(context).accent,
          ),
          recognizer: recognizer,
        ),
      );
      index = match.end;
    }
    if (index < widget.text.length) {
      spans.add(TextSpan(text: widget.text.substring(index)));
    }
    return Text.rich(
      TextSpan(children: spans),
      style: style,
      maxLines: widget.maxLines,
      overflow: widget.overflow,
    );
  }

  Future<void> _open(String url) async {
    final uri = Uri.tryParse(url);
    if (uri == null) return;
    await launchUrl(uri, mode: LaunchMode.externalApplication);
  }
}

String? extractUrl(String text) {
  final match = RegExp(r'https?://[^\s<>"()]+').firstMatch(text);
  return match?.group(0);
}

String domainOf(String url) {
  final uri = Uri.tryParse(url);
  return uri?.host ?? url;
}

class LinkPreview extends StatelessWidget {
  const LinkPreview({super.key, required this.url});

  final String url;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    return Material(
      color: beettyCode,
      child: InkWell(
        onTap: () async {
          final uri = Uri.tryParse(url);
          if (uri != null) {
            await launchUrl(uri, mode: LaunchMode.externalApplication);
          }
        },
        child: Container(
          width: double.infinity,
          constraints: const BoxConstraints(minHeight: 48),
          padding: const EdgeInsets.fromLTRB(12, 10, 12, 10),
          decoration: const BoxDecoration(
            border: Border(left: BorderSide(color: beettySpecial, width: 2)),
          ),
          child: Row(
            children: [
              const Icon(Icons.open_in_new, size: 18, color: beettySpecial),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'EXTERNAL LINK',
                      style: textTheme.labelSmall?.copyWith(
                        color: beettyPink,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                    Text(
                      domainOf(url),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: textTheme.bodyMedium?.copyWith(
                        color: beettyText,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                  ],
                ),
              ),
              Text(
                'OPEN',
                style: textTheme.labelMedium?.copyWith(
                  color: beettySpecial,
                  fontWeight: FontWeight.bold,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
