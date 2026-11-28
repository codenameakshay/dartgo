class C {
  void a() {}
}

void a() {}

extension E on C {
  void b() {
    a();
  }
}
