class A {
  int get foo;
}

augment class A {
  final int _foo;

  const A() : _foo = 0;

  augment int get foo => _foo;
}
