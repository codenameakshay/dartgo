import 'package:flutter/foundation.dart';
class MyWidget(final String p) with Diagnosticable {
  @override
  void debugFillProperties(DiagnosticPropertiesBuilder properties) {
    p;
  }
}
