class A {
  const A();
}

mixin M {}

class C = A with M;

const x = const C();
