class C {}
extension E on C {
  void operator +(int i) {}
  void b() { this + 2; }
}
