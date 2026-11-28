void f(C c) {
  g(c<int>);
}
void g(void Function(int) f) {}
class C {
  void call<T>(T arg) {}
}
