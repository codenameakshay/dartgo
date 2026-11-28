class A {
  @Deprecated('')
  final int foo = 0;
}

int f(Object x) =>
  switch (x) {
    A(:var foo) => foo,
    _ => 0,
  };
