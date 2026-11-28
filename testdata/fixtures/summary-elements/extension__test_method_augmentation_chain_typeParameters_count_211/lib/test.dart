extension A on int {
  void foo<T, U>() {}
}
augment extension A {
  augment void foo<T>() {}
}
augment extension A {
  augment void foo<T>() {}
}
