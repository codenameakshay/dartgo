class C<T> {}

void bar() {
  (C<int>).foo;
}

extension E on Type {
  int get foo => 0;
}
