class B<T> {
  const B();
}

void foo<T>([B<T> b = const B()]) {}
