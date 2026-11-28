import 'dart:async';
import 'package:meta/meta.dart';
void f(C c) {
  unawaited(-c);
}
class C {
  @awaitNotRequired
  Future<void> operator -() => Future.value();
}
