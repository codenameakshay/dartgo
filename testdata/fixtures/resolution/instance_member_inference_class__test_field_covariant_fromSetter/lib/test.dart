class A {
  set foo(covariant num _) {}
}

class B implements A {
  int foo = 0;
}
