class A {}

extension E on A {
  static void f() {}
  static void g([Object p = f]) {}
}
