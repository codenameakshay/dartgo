import 'package:flutter/foundation.dart';
void f() {
  try {} catch (e) {
    FlutterError.reportError(FlutterErrorDetails(exception: e));
  }
}
