class B<T> {
  const B();
}

class C<T> {
  void foo([B<T> b = const B()]) {}
}
