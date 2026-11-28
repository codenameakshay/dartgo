class A {
  static void a<T>() {}
}
class B extends A {
  void b() {
    a<int>;
  }
}
