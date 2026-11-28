class A {
  A({required Future<int> fn});
}

void foo() {
  A(fn: g());
}

Future<int> g() async => 0;
