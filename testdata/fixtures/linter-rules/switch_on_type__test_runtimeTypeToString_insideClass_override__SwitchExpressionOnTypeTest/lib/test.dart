class A {
  void m() {
    (switch (runtimeType.toString()) {
      'A' => null,
      _ => null,
    });
  }

  @override
  MyType get runtimeType => const MyType();
}

class MyType implements Type {
  const MyType();

  @override
  String toString() {
    return 'MyType';
  }
}
