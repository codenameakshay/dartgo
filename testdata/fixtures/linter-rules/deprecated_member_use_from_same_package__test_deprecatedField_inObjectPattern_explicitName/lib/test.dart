class A {
  @Deprecated('')
  final int foo = 0;
}

int f(Object x) =>
  switch (x) {
    A(foo: var bar) => bar,
    _ => 0,
  };
