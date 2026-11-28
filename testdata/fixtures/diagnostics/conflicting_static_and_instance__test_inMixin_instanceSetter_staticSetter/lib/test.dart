mixin A {
  set foo(_) {}
}
class B extends Object with A {
  static set foo(_) {}
}
