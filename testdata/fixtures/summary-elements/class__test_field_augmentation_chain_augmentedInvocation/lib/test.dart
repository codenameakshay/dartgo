class A {
  static const int foo = 0;
}

augment class A {;
  augment static const int foo = augmented();
}
