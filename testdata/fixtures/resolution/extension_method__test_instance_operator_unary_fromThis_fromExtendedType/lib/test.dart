class C {
  void operator -() {}
}
extension E on C {
  void operator -() {}
  void b() { -this; }
}
