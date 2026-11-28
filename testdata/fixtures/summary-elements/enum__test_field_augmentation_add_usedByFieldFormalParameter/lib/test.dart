enum A {
  v(0);
  const A(this.foo);
}

augment enum A {;
  final int foo;
}
