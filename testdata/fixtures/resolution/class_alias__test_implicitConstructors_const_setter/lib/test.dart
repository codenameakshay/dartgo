class A {
  const A();
}

mixin M {
  set(int i) {}
}

class C = A with M;

const x = const C();
