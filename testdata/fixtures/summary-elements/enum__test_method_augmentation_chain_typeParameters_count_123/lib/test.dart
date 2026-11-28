enum A {
  v;
  void foo<T>() {}
}
augment enum A {;
  augment void foo<T, U>() {}
}
augment enum A {;
  augment void foo<T, U, V>() {}
}
