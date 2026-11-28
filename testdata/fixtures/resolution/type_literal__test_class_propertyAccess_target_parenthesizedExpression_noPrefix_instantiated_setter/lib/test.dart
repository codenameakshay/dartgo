class C<T> {}

void bar() {
  (C<int>).foo = 7;
}

extension E on Type {
  set foo(int value) {}
}
