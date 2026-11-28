enum E {
  v;
  set foo(int _) {}
}

void f(E e) {
  (e).foo = 1;
}
