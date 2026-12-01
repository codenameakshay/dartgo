class C {
  const C.named(D d);
}

class D {
  const D();
}

void f() {
  C c = const .named(D());
  print(c);
}
