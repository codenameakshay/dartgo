import 'dart:async';
class A {
  StreamSubscription _subscription;
  A(StreamSubscription subscription) : _subscription = subscription;
  void f(Stream stream) {
    _subscription = stream.listen((_) {});
  }
}
