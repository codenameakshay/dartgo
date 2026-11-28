class C {
  void a() {}
}

void a() {}

extension E on C {
  static void b() {
    a();
  }
}
