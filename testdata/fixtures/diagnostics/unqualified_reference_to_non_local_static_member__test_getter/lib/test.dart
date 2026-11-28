class A {
  static int get a => 0;
}
class B extends A {
  int b() {
    return a;
  }
}
