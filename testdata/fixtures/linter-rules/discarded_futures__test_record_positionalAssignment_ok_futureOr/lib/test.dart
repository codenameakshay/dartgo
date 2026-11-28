import 'dart:async';

void foo() {
  (FutureOr<int>,) _ = (g(),);
}

Future<int> g() async => 0;
void bar((Future<int>,) r) {}
