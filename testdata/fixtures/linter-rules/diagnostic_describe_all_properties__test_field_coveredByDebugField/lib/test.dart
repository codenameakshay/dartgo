import 'package:flutter/foundation.dart';
class MyWidget with Diagnosticable {
  String foo = '';
  String debugFoo = '';

  @override
  void debugFillProperties(DiagnosticPropertiesBuilder properties) {
    debugFoo;
  }
}
