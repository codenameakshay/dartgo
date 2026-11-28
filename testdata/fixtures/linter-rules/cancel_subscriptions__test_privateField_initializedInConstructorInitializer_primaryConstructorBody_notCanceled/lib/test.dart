import 'dart:async';
class A(StreamSubscription subscription) {
  StreamSubscription _subscription;
  this : _subscription = subscription;
  void f(Stream stream) {
    _subscription = stream.listen((_) {});
  }
}
