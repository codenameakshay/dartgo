class A {
  final int foo = 0;
  const A();
}

augment class A {
  augment final int foo = augmented + 1;
}
