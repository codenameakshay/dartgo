enum A {
  v;
  const A();
}

augment enum A {;
  augment int get foo => 0;
}
