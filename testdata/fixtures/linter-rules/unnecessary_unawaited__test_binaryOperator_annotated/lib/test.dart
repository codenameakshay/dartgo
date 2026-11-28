import 'dart:async';
import 'package:meta/meta.dart';
void f(C c) {
  unawaited(c + c);
}
class C {
  @awaitNotRequired
  Future<void> operator +(C c) => Future.value();
}
