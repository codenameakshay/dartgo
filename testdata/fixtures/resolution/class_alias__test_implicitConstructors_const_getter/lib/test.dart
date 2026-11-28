class A {
  const A();
}

mixin M {
  int get i => 0;
}

class C = A with M;

const x = const C();
