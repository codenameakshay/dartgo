void f() {
  g(C()<int>);
}
void g(void Function(int) f) {}
class C {
  void call<T>(T arg) {}
}
