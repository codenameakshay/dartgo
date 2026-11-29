import 'package:flutter/src/foundation/constants.dart';
void f() {
  print('visible');
  if (kDebugMode) print('debug');
  [1].forEach(print);
}
