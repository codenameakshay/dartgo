mixin M {
  void foo() {}
}
class B extends Object with M {
  static void foo() {}
}
