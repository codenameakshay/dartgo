abstract base class A {
  static void a() {}
}
final class B extends A {
  void b() {
    a();
  }
}
