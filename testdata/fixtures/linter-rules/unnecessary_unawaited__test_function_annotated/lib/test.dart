import 'dart:async';
import 'package:meta/meta.dart';
void f() {
  unawaited(f2());
}
@awaitNotRequired
Future<void> f2() => Future.value();
