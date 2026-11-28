class B<T> {
  const B();
}

class C {
  void foo<T>([B<T> b = const B()]) {}
}
