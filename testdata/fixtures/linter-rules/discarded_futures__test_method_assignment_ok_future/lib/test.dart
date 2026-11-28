void f(Future<int> _) {}

void foo() {
  f(g());
}

Future<int> g() async => 0;
