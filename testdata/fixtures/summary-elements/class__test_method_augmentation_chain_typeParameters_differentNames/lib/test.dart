class A {
  void foo<T, U>() {}
}

augment class A {
  augment void foo<U, T>() {}
}
