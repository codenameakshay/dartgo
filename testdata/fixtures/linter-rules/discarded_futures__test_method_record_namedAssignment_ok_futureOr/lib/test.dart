import 'dart:async';

void foo() {
  bar((f: g(),));
}

Future<int> g() async => 0;
void bar(({FutureOr<int> f,}) r) {}
