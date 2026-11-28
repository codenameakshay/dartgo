class B<T> {
  const B();
}

class C<T> {
  const C([B<T> b = const B()]);
}
