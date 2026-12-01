class A {
  int get foo => 0;
}

/// [foo]
extension E<T extends A> on T {}
