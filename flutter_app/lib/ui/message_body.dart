import 'package:flutter/material.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:url_launcher/url_launcher.dart';

import '../theme/beetty_theme.dart';

/// Renders a message body through the Markdown processor.
///
/// Plain text without Markdown syntax renders as a plain paragraph, so this
/// is a safe default for every body. Remote images are never fetched:
/// message payloads are untrusted, and an `![](...)` would otherwise leak a
/// read receipt to whoever controls the URL.
class MessageBody extends StatelessWidget {
  const MessageBody({super.key, required this.text, this.style});

  final String text;
  final TextStyle? style;

  @override
  Widget build(BuildContext context) {
    final base =
        style ?? Theme.of(context).textTheme.bodyLarge ?? const TextStyle();
    return MarkdownBody(
      data: text,
      shrinkWrap: true,
      // Makes long-press/click text selection and the system Copy menu work
      // inside the rendered body.
      selectable: true,
      styleSheet: MarkdownStyleSheet(
        p: base,
        // The TUI paints link URLs green; Markdown here styles every link
        // element alike, so all links take that colour.
        a: base.copyWith(
          color: beettySpecial,
          decoration: TextDecoration.underline,
          decorationColor: beettySpecial,
        ),
        em: base.copyWith(fontStyle: FontStyle.italic),
        strong: base.copyWith(fontWeight: FontWeight.bold),
        del: base.copyWith(decoration: TextDecoration.lineThrough),
        code: base.copyWith(color: beettyPink, backgroundColor: beettyCode),
        codeblockDecoration: const BoxDecoration(color: beettyCode),
        codeblockPadding: const EdgeInsets.all(10),
        h1: base.copyWith(fontSize: 20, fontWeight: FontWeight.bold),
        h2: base.copyWith(fontSize: 18, fontWeight: FontWeight.bold),
        h3: base.copyWith(fontSize: 16, fontWeight: FontWeight.bold),
        blockquote: base.copyWith(color: beettyMuted),
        blockquoteDecoration: BoxDecoration(
          border: Border(left: BorderSide(color: beettyBorder, width: 2)),
        ),
        listBullet: base,
        horizontalRuleDecoration: const BoxDecoration(
          border: Border(top: BorderSide(color: beettySubtle)),
        ),
      ),
      onTapLink: (text, href, title) => _openLink(href, text),
      imageBuilder: (uri, title, alt) => const SizedBox.shrink(),
    );
  }

  Future<void> _openLink(String? href, String? text) async {
    final uri = linkUri(href, text);
    if (uri == null) return;
    await launchUrl(uri, mode: LaunchMode.externalApplication);
  }
}

/// Picks the URL to open for a rendered Markdown link.
///
/// markdown's GFM autolink extension runs the whole URL through
/// `Uri.encodeFull`, which escapes an existing escape again (`%20` becomes
/// `%2520`). For those links the text is still the URL as written, so prefer
/// it when the href is exactly what re-encoding the text produces.
Uri? linkUri(String? href, String? text) {
  final target = text != null && href == Uri.encodeFull(text) ? text : href;
  final uri = target == null ? null : Uri.tryParse(target);
  if (uri == null || (uri.scheme != 'http' && uri.scheme != 'https')) {
    return null;
  }
  return uri;
}
