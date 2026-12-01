class C {
  void call() {}
}

class C2 {
  C something() => C();
}

void f(void Function() callback) {}

void g() {
  f(C2().something());
}
