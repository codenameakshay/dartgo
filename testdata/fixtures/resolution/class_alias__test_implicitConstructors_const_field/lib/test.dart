class A {
  const A();
}

mixin M {
  int i = 0;
}

class C = A with M;

const x = const C();
