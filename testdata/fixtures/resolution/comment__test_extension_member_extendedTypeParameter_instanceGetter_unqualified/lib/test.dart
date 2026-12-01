class A {
  int get foo => 0;
}

extension E<T extends A> on T {
  /// [foo]
  void bar() {}
}
