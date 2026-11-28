class A {
  static void Function() get a => () {};
}

class B extends A {
  void b() {
    a();
  }
}
