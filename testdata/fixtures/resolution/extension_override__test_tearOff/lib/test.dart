class C {}

extension E on C {
  void a(int x) {}
}

f(C c) => E(c).a;
