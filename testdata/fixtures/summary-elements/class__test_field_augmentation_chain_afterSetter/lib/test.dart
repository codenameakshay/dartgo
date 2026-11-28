class A {
  int foo = 0;
}

augment class A {
  augment set foo(int _) {}
}

augment class A {
  augment int foo = 2;
}
