import 'package:flutter/foundation.dart';
class MyWidget(final String p) extends DiagnosticableTree {
  @override
  List<DiagnosticsNode> debugDescribeChildren() {
    p;
    return [];
  }
}
