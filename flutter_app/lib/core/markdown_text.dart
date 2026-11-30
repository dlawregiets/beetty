import 'package:markdown/markdown.dart' as md;

/// Renders Markdown down to plain text for single-flow previews.
///
/// Block structure collapses to single line breaks, formatting and links
/// reduce to their visible text, and entities are decoded. Code content is
/// kept. Plain text without Markdown syntax comes back unchanged.
String markdownToPlainText(String source) {
  final html = md.markdownToHtml(
    source,
    // Same GitHub-flavored syntax the rich renderer understands, so the
    // preview agrees with the detail view.
    extensionSet: md.ExtensionSet.gitHubFlavored,
  );
  var text = html
      .replaceAll(
        RegExp(r'</(p|li|ul|ol|h1|h2|h3|h4|h5|h6|pre|blockquote)>'),
        '\n',
      )
      .replaceAll(RegExp(r'<br\s*/?>'), '\n');
  text = text.replaceAll(RegExp(r'<[^>]*>'), '');
  text = text
      .replaceAll('&amp;', '&')
      .replaceAll('&lt;', '<')
      .replaceAll('&gt;', '>')
      .replaceAll('&quot;', '"')
      .replaceAll('&#x27;', "'")
      .replaceAll('&#39;', "'");
  text = text.replaceAll(RegExp(r'[ \t\f\v]+'), ' ');
  text = text.replaceAll(RegExp(r'(?:\s*\n)+\s*'), '\n');
  return text.trim();
}
