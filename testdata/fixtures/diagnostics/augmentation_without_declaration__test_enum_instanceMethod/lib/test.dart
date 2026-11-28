enum A {
  v;
  const A();
}

augment enum A {;
  augment void foo() {}
}
