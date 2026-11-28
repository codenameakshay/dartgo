enum A {
  v;
  const A();
}

augment enum A {;
  augment final int foo = 0;
}
