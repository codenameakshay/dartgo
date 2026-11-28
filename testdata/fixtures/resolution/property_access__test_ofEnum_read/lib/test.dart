enum E {
  v;
  int get foo => 0;
}

void f(E e) {
  (e).foo;
}
