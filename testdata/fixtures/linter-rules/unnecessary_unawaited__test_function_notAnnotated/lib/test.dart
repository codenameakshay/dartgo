import 'dart:async';
void f() {
  unawaited(f2());
}
Future<void> f2() => Future.value();
