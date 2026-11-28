class A {
  A(Future<int> _);
}

void foo() {
  A(g());
}

Future<int> g() async => 0;
