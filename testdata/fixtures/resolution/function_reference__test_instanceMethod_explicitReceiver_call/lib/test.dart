class C {
  void foo<T>(T a) {}
}

void bar(C c) {
  c.foo.call<int>;
}
