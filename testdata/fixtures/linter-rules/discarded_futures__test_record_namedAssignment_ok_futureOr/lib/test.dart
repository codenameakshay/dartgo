import 'dart:async';

void foo() {
  ({FutureOr<int> f,}) _ = (f: g(),);
}

Future<int> g() async => 0;
