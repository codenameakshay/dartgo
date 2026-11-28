mixin A {
  void foo<T>() {}
}
augment mixin A {
  augment void foo<T>() {}
}
augment mixin A {
  augment void foo<T, U>() {}
}
