class TreeStringSink {
  final StringSink _sink;
  String _indent;

  TreeStringSink({required StringSink sink, required String indent})
    : _sink = sink,
      _indent = indent;

  void withIndent(void Function() f) {
    var saved = _indent;
    _indent = '$saved  ';
    f();
    _indent = saved;
  }

  void write(Object? o) => _sink.write(o);

  void writeElements<T extends Object>(
    String name,
    List<T> elements,
    void Function(T) f,
  ) {
    if (elements.isNotEmpty) {
      writelnWithIndent(name);
      withIndent(() {
        for (var element in elements) {
          f(element);
        }
      });
    }
  }

  void writeHeaderFlags(Map<String, bool> flags) {
    for (var key in flags.keys.toList()..sort()) {
      if (flags[key]!) {
        write(key);
        write(' ');
      }
    }
  }

  void writeIf(bool condition, String str) {
    if (condition) write(str);
  }

  void writeIndent() => _sink.write(_indent);

  void writeIndentedLine(void Function() f) {
    writeIndent();
    f();
    writeln();
  }

  void writeln([Object? o = '']) => _sink.writeln(o);

  void writelnWithIndent(Object? o) {
    writeIndent();
    writeln(o);
  }

  void writeWithIndent(Object? o) {
    writeIndent();
    write(o);
  }
}
