import 'dart:async';

class A {
  FutureOr<int> f() async {
    return Future.value(0);
  }
}
