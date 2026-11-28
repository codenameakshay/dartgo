class A {
  int get foo;
}

augment class A {
  augment int get foo => 0;
}

augment class A {
  augment int get foo;
}
