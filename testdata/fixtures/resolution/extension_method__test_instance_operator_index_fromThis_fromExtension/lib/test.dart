class C {}
extension E on C {
  void operator [](int index) {}
  void b() { this[2]; }
}
