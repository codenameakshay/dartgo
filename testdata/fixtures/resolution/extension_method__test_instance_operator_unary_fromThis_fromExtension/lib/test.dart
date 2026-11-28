class C {}
extension E on C {
  void operator -() {}
  void b() { -this; }
}
