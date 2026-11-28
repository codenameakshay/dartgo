class B<T1, T2> {
  const B();
}

class C {
  void foo([B<int, double> b = const B()]) {}
}
