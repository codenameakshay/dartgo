import 'dart:async';
void f(FutureOr<void> Function() p) {
  p = () {};
}
