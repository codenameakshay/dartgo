class A {
  void foo<T extends int>() {}
}
augment class A {
  augment void foo<T extends String>() {}
}
