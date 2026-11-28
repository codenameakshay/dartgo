import 'dart:async';

void foo() {
  FutureOr<int> _ = switch(1) {
    1 => g(),
    _ => Future.value(1),
  };
}

Future<int> g() async => 0;
