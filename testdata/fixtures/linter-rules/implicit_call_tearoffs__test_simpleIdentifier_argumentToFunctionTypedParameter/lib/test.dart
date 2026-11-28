void f(C c) {
  g(c);
}
void g(void Function() f) {}
class C {
  void call() {}
}
