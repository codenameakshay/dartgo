import 'dart:async';

f(Object? x) {
  if (x case FutureOr<void>()) return;
}
