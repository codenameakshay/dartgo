void f({required Future<int> fn}) {}

void foo() {
  f(fn: g());
}

Future<int> g() async => 0;
