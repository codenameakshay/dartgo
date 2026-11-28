class A {
  void foo<T>() {}
}
augment class A {
  augment void foo<T, U>() {}
}
augment class A {
  augment void foo<T, U, V>() {}
}
