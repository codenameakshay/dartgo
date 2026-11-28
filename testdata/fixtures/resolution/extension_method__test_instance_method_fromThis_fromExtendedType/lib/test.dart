class C {
  void a() {}
}
extension E on C {
  void a() {}
  void b() { this.a(); }
}
