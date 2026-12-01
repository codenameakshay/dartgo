class C {
  static List<C> instances = [C()];
  C get self => this;
}

void f() {
  C c = .instances[0].self;
  print(c);
}
