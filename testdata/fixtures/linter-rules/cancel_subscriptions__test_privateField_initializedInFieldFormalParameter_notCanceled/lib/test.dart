import 'dart:async';
class A {
  StreamSubscription _subscription;
  A(this._subscription);
  void f(Stream stream) {
    _subscription = stream.listen((_) {});
  }
}
