import 'dart:async';
StreamSubscription? f(StreamSubscription? s) {
  StreamSubscription? s2 = s;
  s2?.cancel();
  return s2;
}
