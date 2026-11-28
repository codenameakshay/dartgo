void f() {
  g(C());
}
void g(void Function(int) f) {}
class C {
  void call<T>(T arg) {}
}
