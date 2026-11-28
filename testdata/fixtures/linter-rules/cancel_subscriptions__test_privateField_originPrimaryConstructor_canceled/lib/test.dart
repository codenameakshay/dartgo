import 'dart:async';
class A(var StreamSubscription _subscription) {
  void f(Stream stream) {
    _subscription = stream.listen((_) {});
  }
  void g() {
    _subscription.cancel();
  }
}
