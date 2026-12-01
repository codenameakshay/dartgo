class A {
  A([int x = 0]);
  factory A.foo([int x]);
}

augment class A {
  augment factory A.foo([int x = 0]) = A;
}
