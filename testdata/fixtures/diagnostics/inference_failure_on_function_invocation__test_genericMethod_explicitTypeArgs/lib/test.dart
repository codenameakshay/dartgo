abstract class C {
  void m<T>();
}

void f(C c) {
  c.m<int>();
}
