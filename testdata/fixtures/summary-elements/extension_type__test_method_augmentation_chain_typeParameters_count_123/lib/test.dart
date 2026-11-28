extension type A(int it) {
  void foo<T>() {}
}
augment extension type A(int it) {
  augment void foo<T, U>() {}
}
augment extension type A(int it) {
  augment void foo<T, U, V>() {}
}
