enum A {
  v;
  const A();
}

augment enum A {;
  augment const A.named();
}
