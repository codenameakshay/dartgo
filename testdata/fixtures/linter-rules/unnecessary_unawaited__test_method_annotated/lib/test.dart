import 'dart:async';
import 'package:meta/meta.dart';
void f(C c) {
  unawaited(c.m());
}
class C {
  @awaitNotRequired
  Future<void> m() => Future.value();
}
