extension type A([int x = 0]) {
  factory A.foo([int x]) = A;
}

augment extension type A {
  augment factory A.foo([int x = 0]);
}
