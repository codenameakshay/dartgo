class A {
  static void foo<T, U>() {}
}
augment class A {
  augment static void foo<T>();
}
