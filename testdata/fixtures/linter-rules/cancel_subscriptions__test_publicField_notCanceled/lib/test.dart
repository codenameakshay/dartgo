import 'dart:async';
class A {
  late StreamSubscription subscription;
  void f(Stream stream) {
    subscription = stream.listen((_) {});
  }
}
