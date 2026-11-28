import 'dart:async';
// ignore: unused_field_from_primary_constructor
class A(var StreamSubscription _subscription) {
  void f(Stream stream) {
    _subscription = stream.listen((_) {});
  }
}
