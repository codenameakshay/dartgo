class C {
  static List<C> instances = [C()];
  C method() => this;
}

void f() {
  C c = .instances[0].method();
  print(c);
}
