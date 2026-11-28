class A {
  A({required int f});
}

class B extends A {
  B({
    /// [int]
    required super.f,
  });
}
