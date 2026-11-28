// The two inline expectation markups of the analyzer's tests.
//
// Diagnostic comments (resolveTestCodeWithDiagnostics and friends):
//   code line
//   //   ^^^                                      range on the code line above
//   // [diag.name][column 2][length 3] message    column and length are 1-based, optional
//   // [context 1] message                        a context message at the caret above
// A diagnostic with `[context N]` refers to the context message numbered N.
// The comment lines are removed to get the code under test.
//
// Range markers (TestCode.parse): `[!...!]`, `/*0*/` positions, `/*[0*/ .. /*0]*/` ranges,
// a bare `^` for position 0 and `/**/` as zero-width noise; all removed from the code.

class Expected {
  String file;
  int offset;
  int length;
  String code;
  String? message;
  List<ExpectedContext> contexts;
  Expected({
    required this.file,
    required this.offset,
    required this.length,
    required this.code,
    this.message,
    this.contexts = const [],
  });

  Map<String, Object?> toJson() => {
    'offset': offset,
    'length': length,
    'code': code,
    if (message != null) 'message': message,
    if (contexts.isNotEmpty) 'contexts': [for (final c in contexts) c.toJson()],
  };
}

class ExpectedContext {
  String file;
  int offset;
  int length;
  String message;
  ExpectedContext(this.file, this.offset, this.length, this.message);
  Map<String, Object?> toJson() => {
    'file': file,
    'offset': offset,
    'length': length,
    'message': message,
  };
}

final _caret = RegExp(r'^\s*//\s*(\^+)\s*$');
final _diag = RegExp(r'^\s*//\s*\[(diag|lint)\.([A-Za-z0-9_]+)\]((?:\[[^\]]*\])*)\s?(.*)$');
final _ctx = RegExp(r'^\s*//\s*\[context (\d+)\]\s?(.*)$');
final _opt = RegExp(r'\[(column|length|context) (\d+)\]');

bool hasDiagnosticMarkup(String code) =>
    code.split('\n').any((l) => _diag.hasMatch(l) || _ctx.hasMatch(l));

class Markup {
  final String code;
  final List<Expected> expected;
  final List<(int number, ExpectedContext)> contexts;
  Markup(this.code, this.expected, this.contexts);
}

Markup parseDiagnosticMarkup(String file, String text) {
  final lines = text.split('\n');
  final clean = StringBuffer();
  var codeLineStart = 0;
  (int, int)? caret;
  final expected = <Expected>[];
  final pending = <(Expected, List<int>)>[];
  final contexts = <(int, ExpectedContext)>[];
  for (var i = 0; i < lines.length; i++) {
    final line = lines[i];
    final last = i == lines.length - 1;
    final m = _caret.firstMatch(line);
    if (m != null) {
      caret = (codeLineStart + line.indexOf('^'), m.group(1)!.length);
      continue;
    }
    final d = _diag.firstMatch(line);
    if (d != null) {
      var offset = caret?.$1 ?? -1;
      var length = caret?.$2 ?? -1;
      final ctxNumbers = <int>[];
      for (final o in _opt.allMatches(d.group(3)!)) {
        final n = int.parse(o.group(2)!);
        switch (o.group(1)) {
          case 'column':
            offset = codeLineStart + n - 1;
          case 'length':
            length = n;
          case 'context':
            ctxNumbers.add(n);
        }
      }
      final prefix = d.group(1) == 'lint' ? 'lint.' : 'diag.';
      final e = Expected(
        file: file,
        offset: offset,
        length: length,
        code: '$prefix${d.group(2)}',
        message: d.group(4),
      );
      expected.add(e);
      pending.add((e, ctxNumbers));
      continue;
    }
    final c = _ctx.firstMatch(line);
    if (c != null) {
      contexts.add((
        int.parse(c.group(1)!),
        ExpectedContext(file, caret?.$1 ?? -1, caret?.$2 ?? -1, c.group(2)!),
      ));
      continue;
    }
    codeLineStart = clean.length;
    clean.write(line);
    if (!last) clean.write('\n');
    caret = null;
  }
  for (final (e, numbers) in pending) {
    e.contexts = [
      for (final n in numbers)
        for (final (k, ctx) in contexts)
          if (k == n) ctx,
    ];
  }
  return Markup(clean.toString(), expected, contexts);
}

class Ranges {
  final String code;
  final List<(int, int)> ranges;
  Ranges(this.code, this.ranges);
}

Ranges parseRanges(String marked) {
  final out = StringBuffer();
  final starts = <int, int>{};
  final ends = <int, int>{};
  final startPattern = RegExp(r'/\*\[(\d+)\*/');
  final endPattern = RegExp(r'/\*(\d+)\]\*/');
  final positionPattern = RegExp(r'/\*(\d+)\*/');
  var i = 0;
  while (i < marked.length) {
    final rest = marked.substring(i);
    if (rest.startsWith('^')) {
      i += 1;
    } else if (rest.startsWith('[!')) {
      starts[0] = out.length;
      i += 2;
    } else if (rest.startsWith('!]')) {
      ends[0] = out.length;
      i += 2;
    } else if (startPattern.matchAsPrefix(rest) case final m?) {
      starts[int.parse(m.group(1)!)] = out.length;
      i += m.end;
    } else if (endPattern.matchAsPrefix(rest) case final m?) {
      ends[int.parse(m.group(1)!)] = out.length;
      i += m.end;
    } else if (positionPattern.matchAsPrefix(rest) case final m?) {
      i += m.end;
    } else if (rest.startsWith('/**/')) {
      i += 4;
    } else {
      out.writeCharCode(marked.codeUnitAt(i));
      i += 1;
    }
  }
  final keys = starts.keys.toList()..sort();
  return Ranges(out.toString(), [
    for (final k in keys)
      if (ends.containsKey(k)) (starts[k]!, ends[k]! - starts[k]!),
  ]);
}
