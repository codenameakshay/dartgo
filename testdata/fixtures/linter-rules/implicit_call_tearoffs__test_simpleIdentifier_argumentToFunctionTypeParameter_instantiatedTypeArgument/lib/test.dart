void f(C c) {
  g(c);
}
void g(void Function(int) f) {}
class C {
  void call<T>(T arg) {}
}
