import 'dart:async';

void foo() {
  bar((g(),));
}

Future<int> g() async => 0;
void bar((FutureOr<int>,) r) {}
