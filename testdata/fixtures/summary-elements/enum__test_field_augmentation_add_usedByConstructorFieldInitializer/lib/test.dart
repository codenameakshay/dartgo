enum A {
  v;
  const A() : foo = 0;
}

augment enum A {;
  final int foo;
}
