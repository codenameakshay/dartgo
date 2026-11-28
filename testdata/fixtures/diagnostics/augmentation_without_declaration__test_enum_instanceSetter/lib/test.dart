enum A {
  v;
  const A();
}

augment enum A {;
  augment set foo(int _) {}
}
