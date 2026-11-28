void f() {
  g(C());
}
class C {
  void call() {}
}
void g(void Function() f) {}
