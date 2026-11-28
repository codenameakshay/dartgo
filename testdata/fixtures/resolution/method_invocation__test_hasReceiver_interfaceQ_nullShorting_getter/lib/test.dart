abstract class C {
  void Function(C) get foo;
}

void f(C? c) {
  c?.foo(c);
}
